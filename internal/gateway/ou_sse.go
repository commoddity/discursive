package gateway

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// ouSSENormalizer rewrites OpenUncensored/vLLM SSE chunks into the shape
// Cursor's agent expects (and DeepSeek emits):
//   - merge split tool_call fragments that share an index into one entry with
//     id, type and complete function.arguments
//   - keep thinking only in reasoning_content (Cursor ignores `reasoning`)
//   - strip non-standard top-level/delta fields (token_ids, stop_reason, ...)
type ouSSENormalizer struct {
	r   io.Reader
	buf []byte
	out []byte
	eof bool
}

func newOUSSENormalizer(r io.Reader) *ouSSENormalizer {
	return &ouSSENormalizer{r: r}
}

func (n *ouSSENormalizer) Read(p []byte) (int, error) {
	for len(n.out) == 0 {
		if len(n.buf) > 0 {
			if idx := bytes.Index(n.buf, []byte("\n\n")); idx >= 0 {
				event := string(n.buf[:idx+2])
				n.buf = n.buf[idx+2:]
				n.out = normalizeOUEvent(event)
				continue
			}
		}
		if n.eof {
			if len(n.buf) > 0 {
				rest := string(n.buf)
				n.buf = nil
				n.out = normalizeOUEvent(rest)
				continue
			}
			return 0, io.EOF
		}
		tmp := make([]byte, 32*1024)
		nr, err := n.r.Read(tmp)
		if nr > 0 {
			n.buf = append(n.buf, tmp[:nr]...)
		}
		if err == io.EOF {
			n.eof = true
		} else if err != nil {
			return 0, err
		}
	}
	n2 := copy(p, n.out)
	n.out = n.out[n2:]
	return n2, nil
}

// normalizeOUEvent rewrites one complete SSE event (ending in blank line).
func normalizeOUEvent(event string) []byte {
	if !strings.Contains(event, "data:") {
		return []byte(event)
	}
	var out strings.Builder
	for _, line := range strings.SplitAfter(event, "\n") {
		if !strings.HasPrefix(line, "data:") {
			out.WriteString(line)
			continue
		}
		trimmed := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if trimmed == "" || trimmed == "[DONE]" {
			out.WriteString(line)
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
			out.WriteString(line)
			continue
		}
		if !normalizeOUChunk(obj) {
			out.WriteString(line)
			continue
		}
		raw, err := json.Marshal(obj)
		if err != nil {
			out.WriteString(line)
			continue
		}
		out.WriteString("data: ")
		out.Write(raw)
		if strings.HasSuffix(line, "\n") {
			out.WriteString("\n")
		}
	}
	return []byte(out.String())
}

func normalizeOUChunk(obj map[string]any) bool {
	changed := false
	for _, k := range []string{"prompt_token_ids", "prompt_text", "token_ids", "stop_reason"} {
		if _, ok := obj[k]; ok {
			delete(obj, k)
			changed = true
		}
	}
	choices, ok := obj["choices"].([]any)
	if !ok {
		return changed
	}
	for _, chAny := range choices {
		ch, ok := chAny.(map[string]any)
		if !ok {
			continue
		}
		if _, ok := ch["stop_reason"]; ok {
			delete(ch, "stop_reason")
			changed = true
		}
		delta, ok := ch["delta"].(map[string]any)
		if !ok {
			continue
		}
		if r, hasReasoning := delta["reasoning"]; hasReasoning {
			rc, _ := delta["reasoning_content"].(string)
			if rc == "" {
				if rs, ok := r.(string); ok && rs != "" {
					delta["reasoning_content"] = rs
				}
			}
			delete(delta, "reasoning")
			changed = true
		}
		if tc, ok := delta["tool_calls"].([]any); ok {
			merged, mergedChanged := mergeOUToolCalls(tc)
			if mergedChanged {
				delta["tool_calls"] = merged
				changed = true
			}
		}
	}
	return changed
}

// mergeOUToolCalls combines split fragments that share an index into a single
// tool_call entry: {index, id, type:"function", function:{name, arguments}}.
func mergeOUToolCalls(tc []any) ([]any, bool) {
	type acc struct {
		index   int
		id      string
		name    string
		args    string
		hasType bool
	}
	order := []int{}
	byIdx := map[int]*acc{}
	changed := false
	for _, item := range tc {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		idx := 0
		if v, ok := m["index"].(float64); ok {
			idx = int(v)
		}
		a, ok := byIdx[idx]
		if !ok {
			a = &acc{index: idx}
			byIdx[idx] = a
			order = append(order, idx)
		}
		if len(tc) > 1 {
			changed = true
		}
		if id, ok := m["id"].(string); ok && id != "" {
			a.id = id
		}
		if t, ok := m["type"].(string); ok && t != "" {
			a.hasType = true
		}
		if fn, ok := m["function"].(map[string]any); ok {
			if n, ok := fn["name"].(string); ok && n != "" {
				a.name = n
			}
			if args, ok := fn["arguments"].(string); ok && args != "" {
				a.args += args
			}
		}
	}
	if !changed {
		return tc, false
	}
	out := make([]any, 0, len(order))
	for _, idx := range order {
		a := byIdx[idx]
		typ := "function"
		if !a.hasType {
			typ = "function"
		}
		fn := map[string]any{"name": a.name}
		if a.args != "" {
			fn["arguments"] = a.args
		} else {
			fn["arguments"] = ""
		}
		entry := map[string]any{
			"index":    a.index,
			"type":     typ,
			"function": fn,
		}
		if a.id != "" {
			entry["id"] = a.id
		}
		out = append(out, entry)
	}
	return out, true
}

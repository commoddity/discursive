package gateway

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestOUSSENormalizer_MergesSplitToolCallAndStripsExtras(t *testing.T) {
	raw := strings.Join([]string{
		`data: {"id":"c1","object":"chat.completion.chunk","model":"glm","choices":[{"index":0,"delta":{"role":"assistant"}}],"prompt_token_ids":null,"prompt_text":null}`,
		``,
		`data: {"id":"c1","object":"chat.completion.chunk","model":"glm","choices":[{"index":0,"delta":{"reasoning":" ","reasoning_content":" "}}],"token_ids":null}`,
		``,
		`data: {"id":"c1","object":"chat.completion.chunk","model":"glm","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"Shell"}},{"index":0,"function":{"arguments":"{\"command\":\"ls\"}"}}]}}],"token_ids":null}`,
		``,
		`data: {"id":"c1","object":"chat.completion.chunk","model":"glm","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls","stop_reason":154829}]}`,
		``,
		`data: [DONE]`,
		``,
	}, "\n")

	out, err := io.ReadAll(newOUSSENormalizer(strings.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, bad := range []string{"prompt_token_ids", `"prompt_text"`, `"token_ids"`, `"stop_reason"`, `"reasoning"`} {
		if strings.Contains(got, bad) {
			t.Errorf("output still contains %s: %s", bad, got)
		}
	}
	var sawMerged bool
	for _, line := range strings.Split(got, "\n") {
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data: "))
		if payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(payload), &obj); err != nil {
			t.Fatalf("invalid JSON after normalization: %v: %s", err, payload)
		}
		choices, _ := obj["choices"].([]any)
		if len(choices) == 0 {
			continue
		}
		ch := choices[0].(map[string]any)
		delta, _ := ch["delta"].(map[string]any)
		tc, ok := delta["tool_calls"].([]any)
		if !ok || len(tc) != 1 {
			continue
		}
		entry := tc[0].(map[string]any)
		fn, _ := entry["function"].(map[string]any)
		if entry["id"] != "call_1" || fn["name"] != "Shell" || fn["arguments"] != `{"command":"ls"}` {
			t.Errorf("merged tool_call wrong: %#v", entry)
		}
		sawMerged = true
	}
	if !sawMerged {
		t.Fatalf("expected one merged tool_call, got:\n%s", got)
	}
}

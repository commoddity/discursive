package gateway

import (
	"strings"
	"testing"

	"github.com/commoddity/discursive/internal/config"
)

func testConfig() SanitizeConfig {
	cfg := DefaultSanitizeConfig()
	cfg.ThinkingDisabled = true
	return cfg
}

func TestSanitizeRequest_K3Thinking(t *testing.T) {
	body := map[string]any{
		"model":       "gpt-4o",
		"messages":    []any{map[string]any{"role": "user", "content": "hi"}},
		"thinking":    map[string]any{"type": "enabled"},
		"temperature": 0.7,
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if res.Model != "kimi-k3" || res.Provider != config.ProviderMoonshot {
		t.Fatalf("route: %+v", res)
	}
	if res.Body["reasoning_effort"] != "low" {
		t.Fatalf("reasoning_effort: %v", res.Body["reasoning_effort"])
	}
	if res.Effort != "low" {
		t.Fatalf("Effort: %q", res.Effort)
	}
	if _, ok := res.Body["thinking"]; ok {
		t.Fatal("thinking should be stripped for K3")
	}
	if _, ok := res.Body["temperature"]; ok {
		t.Fatal("temperature should be stripped")
	}
}

func TestSanitizeRequest_K3EffortFromConfig(t *testing.T) {
	tests := []struct {
		name   string
		effort string
		want   string
	}{
		{name: "high", effort: "high", want: "high"},
		{name: "max", effort: "max", want: "max"},
		{name: "low", effort: "low", want: "low"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.EffortByModel = map[string]string{config.ModelKimiK3: tt.effort}
			body := map[string]any{
				"model":    "kimi-k3",
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			}
			res, err := SanitizeRequest(body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if res.Body["reasoning_effort"] != tt.want {
				t.Fatalf("reasoning_effort: %v want %q", res.Body["reasoning_effort"], tt.want)
			}
			if res.Effort != tt.want {
				t.Fatalf("Effort: %q", res.Effort)
			}
		})
	}
}

func TestSanitizeRequest_DeepSeekEffortFromConfig(t *testing.T) {
	tests := []struct {
		name       string
		effort     string
		wantThink  string
		wantEffort any // nil means absent
		logEffort  string
	}{
		{name: "off", effort: "off", wantThink: "disabled", wantEffort: nil, logEffort: "off"},
		{name: "low", effort: "low", wantThink: "enabled", wantEffort: "low", logEffort: "low"},
		{name: "high", effort: "high", wantThink: "enabled", wantEffort: "high", logEffort: "high"},
		{name: "max", effort: "max", wantThink: "enabled", wantEffort: "max", logEffort: "max"},
		{name: "medium maps to high", effort: "medium", wantThink: "enabled", wantEffort: "high", logEffort: "high"},
		{name: "xhigh maps to high", effort: "xhigh", wantThink: "enabled", wantEffort: "high", logEffort: "high"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.EffortByModel = map[string]string{config.ModelDeepSeekV4Pro: tt.effort}
			if tt.wantThink == "enabled" {
				cfg.ThinkingEnabledByModel = map[string]bool{config.ModelDeepSeekV4Pro: true}
			}
			body := map[string]any{
				"model":    "deepseek-v4-pro",
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			}
			res, err := SanitizeRequest(body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			thinking, ok := res.Body["thinking"].(map[string]any)
			if !ok || thinking["type"] != tt.wantThink {
				t.Fatalf("thinking: %v", res.Body["thinking"])
			}
			got, has := res.Body["reasoning_effort"]
			if tt.wantEffort == nil {
				if has {
					t.Fatalf("expected no reasoning_effort, got %v", got)
				}
			} else if got != tt.wantEffort {
				t.Fatalf("reasoning_effort: %v want %v", got, tt.wantEffort)
			}
			if res.Effort != tt.logEffort {
				t.Fatalf("Effort: %q want %q", res.Effort, tt.logEffort)
			}
		})
	}
}

func TestSanitizeRequest_OpenUncensoredThinking(t *testing.T) {
	tests := []struct {
		name       string
		thinkingOn bool
		effort     string
		wantEffort string
		logEffort  string
	}{
		{name: "thinking off", thinkingOn: false, effort: "high", wantEffort: "none", logEffort: "off"},
		{name: "thinking on high", thinkingOn: true, effort: "high", wantEffort: "high", logEffort: "high"},
		{name: "thinking on low", thinkingOn: true, effort: "low", wantEffort: "low", logEffort: "low"},
		{name: "thinking on max", thinkingOn: true, effort: "max", wantEffort: "max", logEffort: "max"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.EffortByModel = map[string]string{config.ModelOpenUncensoredDeepSeekFlash: tt.effort}
			cfg.ThinkingEnabledByModel = map[string]bool{config.ModelOpenUncensoredDeepSeekFlash: tt.thinkingOn}
			body := map[string]any{
				"model":    config.ModelOpenUncensoredDeepSeekFlash,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
				"thinking": map[string]any{"type": "enabled"},
			}
			res, err := SanitizeRequest(body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if res.Provider != config.ProviderOpenUncensored {
				t.Fatalf("provider: %s", res.Provider)
			}
			if _, ok := res.Body["thinking"]; ok {
				t.Fatal("thinking object should be stripped for OpenUncensored")
			}
			if res.Body["reasoning_effort"] != tt.wantEffort {
				t.Fatalf("reasoning_effort: %v want %q", res.Body["reasoning_effort"], tt.wantEffort)
			}
			if res.Effort != tt.logEffort {
				t.Fatalf("Effort: %q want %q", res.Effort, tt.logEffort)
			}
		})
	}
}

func TestSanitizeRequest_K2Thinking(t *testing.T) {
	body := map[string]any{
		"model":            "gpt-4o-mini",
		"messages":         []any{map[string]any{"role": "user", "content": "hi"}},
		"reasoning_effort": "high",
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	thinking, ok := res.Body["thinking"].(map[string]any)
	if !ok || thinking["type"] != "enabled" {
		t.Fatalf("thinking: %v (K2.7 Code always thinks)", res.Body["thinking"])
	}
	if _, ok := res.Body["reasoning_effort"]; ok {
		t.Fatal("reasoning_effort should be stripped for K2.7")
	}
	if res.Effort != "on" {
		t.Fatalf("Effort: %q", res.Effort)
	}
}

func TestSanitizeRequest_K2EffortFromConfig(t *testing.T) {
	// Kimi K2.7 Code always thinks — the configured effort is ignored.
	cfg := testConfig()
	body := map[string]any{
		"model":    "kimi-k2.7-code",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}
	res, err := SanitizeRequest(body, cfg)
	if err != nil {
		t.Fatal(err)
	}
	thinking, ok := res.Body["thinking"].(map[string]any)
	if !ok || thinking["type"] != "enabled" {
		t.Fatalf("thinking: %v (K2.7 Code always thinks)", res.Body["thinking"])
	}
	if _, has := res.Body["reasoning_effort"]; has {
		t.Fatal("reasoning_effort must not be sent for K2.7")
	}
	if res.Effort != "on" {
		t.Fatalf("Effort: %q", res.Effort)
	}
}

func TestSanitizeRequest_DeepSeekFlashLowFromRequestBody(t *testing.T) {
	// Dashboard is authoritative for DeepSeek; Cursor's request effort must not
	// override the dashboard setting. With thinking enabled and effort high in
	// the dashboard, a request asking for low still yields high.
	cfg := testConfig()
	cfg.ThinkingEnabledByModel = map[string]bool{config.ModelDeepSeekFlash: true}
	cfg.EffortByModel = map[string]string{config.ModelDeepSeekFlash: "high"}
	body := map[string]any{
		"model":            "deepseek-flash",
		"messages":         []any{map[string]any{"role": "user", "content": "hi"}},
		"reasoning_effort": "low",
	}
	res, err := SanitizeRequest(body, cfg)
	if err != nil {
		t.Fatal(err)
	}
	thinking, ok := res.Body["thinking"].(map[string]any)
	if !ok || thinking["type"] != "enabled" {
		t.Fatalf("thinking: %v", res.Body["thinking"])
	}
	if got, _ := res.Body["reasoning_effort"].(string); got != "high" {
		t.Fatalf("reasoning_effort: %v want high (dashboard)", res.Body["reasoning_effort"])
	}
	if res.CursorEffort != "low" {
		t.Fatalf("CursorEffort: %q want low", res.CursorEffort)
	}
}

func TestSanitizeRequest_DeepSeekThinking(t *testing.T) {
	body := map[string]any{
		"model":    "o1",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if res.Provider != config.ProviderDeepSeek {
		t.Fatalf("provider: %s", res.Provider)
	}
	thinking, ok := res.Body["thinking"].(map[string]any)
	if !ok || thinking["type"] != "disabled" {
		t.Fatalf("thinking: %v", res.Body["thinking"])
	}
}

func TestSanitizeRequest_MaxTokens(t *testing.T) {
	tests := []struct {
		name string
		body map[string]any
		want int
	}{
		{
			name: "maps max_completion_tokens",
			body: map[string]any{
				"model": "gpt-4o-mini", "max_completion_tokens": float64(500),
				"messages": []any{},
				"tools":    []any{probeTool()},
			},
			want: 500,
		},
		{
			name: "default when missing",
			body: map[string]any{
				"model":    "gpt-4o-mini",
				"messages": []any{},
				"tools":    []any{probeTool()},
			},
			want: defaultMaxTokens,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := SanitizeRequest(tt.body, testConfig())
			if err != nil {
				t.Fatal(err)
			}
			got, ok := jsonNumberInt(res.Body["max_tokens"])
			if !ok || got != tt.want {
				t.Fatalf("max_tokens: got %d want %d", got, tt.want)
			}
		})
	}
}

func TestSanitizeRequest_ReasoningPlaceholder(t *testing.T) {
	body := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []any{
			map[string]any{
				"role": "assistant",
				"tool_calls": []any{
					map[string]any{
						"id":   "call_1",
						"type": "function",
						"function": map[string]any{
							"name":      "read",
							"arguments": "{}",
						},
					},
				},
			},
		},
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	msgs := res.Body["messages"].([]any)
	assistant := msgs[0].(map[string]any)
	if assistant["reasoning_content"] != reasoningPlaceholder {
		t.Fatalf("reasoning_content: %v", assistant["reasoning_content"])
	}
}

func TestSanitizeRequest_DeveloperToSystem(t *testing.T) {
	body := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []any{
			map[string]any{"role": "developer", "content": "rules"},
			map[string]any{"role": "user", "content": "hi"},
		},
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	msgs := res.Body["messages"].([]any)
	if msgs[0].(map[string]any)["role"] != "system" {
		t.Fatalf("role: %v", msgs[0])
	}
}

func TestSanitizeRequest_FullPipelineResponses(t *testing.T) {
	body := map[string]any{
		"model":        "gpt-4o-mini",
		"instructions": "You are helpful.",
		"input": []any{
			map[string]any{"role": "user", "content": "Build a todo app"},
			map[string]any{"role": "assistant", "content": "Starting scaffold."},
			map[string]any{"role": "user", "content": "Continue the build"},
		},
		"tools": []any{
			map[string]any{
				"type":       "function",
				"name":       "read_file",
				"parameters": map[string]any{"type": "object", "properties": map[string]any{"path": map[string]any{"type": "string"}}},
			},
		},
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	msgs := res.Body["messages"].([]any)
	if len(msgs) != 4 {
		t.Fatalf("messages len: %d", len(msgs))
	}
	if msgs[0].(map[string]any)["role"] != "system" {
		t.Fatal("expected system from instructions")
	}
	if _, ok := res.Body["input"]; ok {
		t.Fatal("input should be removed")
	}
}

func TestSanitizeRequest_DeepSeekPipeline(t *testing.T) {
	body := map[string]any{
		"model":    "o3-mini",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if res.Model != config.ModelDeepSeekFlash {
		t.Fatalf("model: %s", res.Model)
	}
}

func TestSanitizeRequest_PassesImagesForDeepSeekZai(t *testing.T) {
	// Images are no longer stripped by the sanitizer — the vision describer
	// (called later in handleChatCompletions) handles image_url parts for
	// zai + deepseek by describing them via glm-4.6v.
	tests := []struct {
		name  string
		body  map[string]any
		check func(t *testing.T, res SanitizeResult)
	}{
		{
			name: "deepseek chat image_url passes through",
			body: map[string]any{
				"model": "o3-mini",
				"messages": []any{
					map[string]any{
						"role": "user",
						"content": []any{
							map[string]any{"type": "text", "text": "hello"},
							map[string]any{
								"type":      "image_url",
								"image_url": map[string]any{"url": "data:image/png;base64,abc"},
							},
						},
					},
				},
			},
			check: func(t *testing.T, res SanitizeResult) {
				if res.Provider != config.ProviderDeepSeek || res.Model != config.ModelDeepSeekFlash {
					t.Fatalf("route: %s/%s", res.Provider, res.Model)
				}
				// No system warning should be prepended (sanitizer no longer strips).
				msgs := res.Body["messages"].([]any)
				if len(msgs) != 1 {
					t.Fatalf("expected 1 message, got %d", len(msgs))
				}
				// Verify image_url part is still present.
				parts := msgs[0].(map[string]any)["content"].([]any)
				found := false
				for _, p := range parts {
					m, ok := p.(map[string]any)
					if !ok {
						continue
					}
					if stringField(m, "type") == "image_url" {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected image_url to pass through sanitizer")
				}
			},
		},
		{
			name: "deepseek responses input_image passes through",
			body: map[string]any{
				"model": "o3-mini",
				"input": []any{
					map[string]any{
						"type":      "input_image",
						"image_url": "https://example.com/shot.png",
					},
					map[string]any{"role": "user", "content": "what do you see?"},
				},
			},
			check: func(t *testing.T, res SanitizeResult) {
				// No system warning — images pass through.
				msgs := res.Body["messages"].([]any)
				if len(msgs) < 2 {
					t.Fatalf("expected at least 2 messages, got %d", len(msgs))
				}
				// First message should be from input_image (may be a content array or single image_url part).
				first := msgs[0].(map[string]any)
				content := first["content"]
				found := false
				switch c := content.(type) {
				case []any:
					for _, p := range c {
						m, ok := p.(map[string]any)
						if !ok {
							continue
						}
						if _, ok := m["image_url"]; ok {
							found = true
						}
					}
				case map[string]any:
					if _, ok := c["image_url"]; ok {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected image_url in content: %T %v", content, content)
				}
			},
		},
		{
			name: "deepseek responses content parts image_url passes through",
			body: map[string]any{
				"model": "o1",
				"input": []any{
					map[string]any{
						"role": "user",
						"content": []any{
							map[string]any{"type": "input_text", "text": "describe"},
							map[string]any{
								"type":      "image_url",
								"image_url": map[string]any{"url": "https://example.com/a.png"},
							},
						},
					},
				},
			},
			check: func(t *testing.T, res SanitizeResult) {
				if res.Model != "deepseek-v4-pro" {
					t.Fatalf("model: %s", res.Model)
				}
				msgs := res.Body["messages"].([]any)
				if len(msgs) != 1 {
					t.Fatalf("expected 1 message, got %d", len(msgs))
				}
				content := msgs[0].(map[string]any)["content"]
				parts, ok := content.([]any)
				if !ok {
					t.Fatalf("expected content parts, got %T", content)
				}
				found := false
				for _, p := range parts {
					m, ok := p.(map[string]any)
					if !ok {
						continue
					}
					if stringField(m, "type") == "image_url" {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected image_url in parts: %v", parts)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := SanitizeRequest(tt.body, testConfig())
			if err != nil {
				t.Fatal(err)
			}
			tt.check(t, res)
		})
	}
}

func TestSanitizeRequest_PassesImagesForKimi(t *testing.T) {
	tests := []struct {
		name  string
		model string
		body  map[string]any
	}{
		{
			name:  "kimi k3 passes image_url through",
			model: "gpt-4o",
			body: map[string]any{
				"model": "gpt-4o",
				"messages": []any{
					map[string]any{
						"role": "user",
						"content": []any{
							map[string]any{"type": "text", "text": "describe this"},
							map[string]any{
								"type":      "image_url",
								"image_url": map[string]any{"url": "data:image/png;base64,abc"},
							},
						},
					},
				},
			},
		},
		{
			name:  "kimi k2.7 passes image_url through",
			model: "gpt-4o-mini",
			body: map[string]any{
				"model": "gpt-4o-mini",
				"messages": []any{
					map[string]any{
						"role": "user",
						"content": []any{
							map[string]any{
								"type":      "image_url",
								"image_url": map[string]any{"url": "data:image/png;base64,abc"},
							},
						},
					},
				},
			},
		},
		{
			name:  "kimi k2.7 responses input_image passes through",
			model: "gpt-4o-mini",
			body: map[string]any{
				"model": "gpt-4o-mini",
				"input": []any{
					map[string]any{
						"type":      "input_image",
						"image_url": "https://example.com/shot.png",
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := SanitizeRequest(tt.body, testConfig())
			if err != nil {
				t.Fatal(err)
			}
			if res.Provider != config.ProviderMoonshot {
				t.Fatalf("expected Moonshot provider, got %s", res.Provider)
			}
			assertNoImageOmittedPlaceholder(t, res.Body["messages"])
		})
	}
}

func TestSanitizeRequest_NoWarningForKimiWithImages(t *testing.T) {
	body := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []any{
			map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{"type": "text", "text": "hello"},
					map[string]any{
						"type":      "image_url",
						"image_url": map[string]any{"url": "data:image/png;base64,abc"},
					},
				},
			},
		},
	}
	res, err := SanitizeRequest(body, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	msgs := res.Body["messages"].([]any)
	// First message should NOT be a system warning
	if first, ok := msgs[0].(map[string]any); ok {
		if stringField(first, "role") == "system" {
			if strings.Contains(stringField(first, "content"), "does not support vision") {
				t.Fatal("Kimi should not get image-stripped warning")
			}
		}
	}
}

func assertNoImageOmittedPlaceholder(t *testing.T, v any) {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		if stringField(x, "text") == imageOmittedPlaceholder {
			t.Fatalf("found imageOmittedPlaceholder in Kimi output: %v", x)
		}
		for _, child := range x {
			assertNoImageOmittedPlaceholder(t, child)
		}
	case []any:
		for _, child := range x {
			assertNoImageOmittedPlaceholder(t, child)
		}
	}
}

func TestSanitizeRequest_ZaiEffortFromConfig(t *testing.T) {
	// glm-5.3 always thinks (disabled is not supported); effort is low|high|max.
	tests := []struct {
		name       string
		effort     string
		wantThink  string
		wantEffort any // nil means absent
		logEffort  string
	}{
		{name: "off maps to low", effort: "off", wantThink: "enabled", wantEffort: "low", logEffort: "low"},
		{name: "low", effort: "low", wantThink: "enabled", wantEffort: "low", logEffort: "low"},
		{name: "high", effort: "high", wantThink: "enabled", wantEffort: "high", logEffort: "high"},
		{name: "max", effort: "max", wantThink: "enabled", wantEffort: "max", logEffort: "max"},
		{name: "medium maps to high", effort: "medium", wantThink: "enabled", wantEffort: "high", logEffort: "high"},
		{name: "xhigh maps to max", effort: "xhigh", wantThink: "enabled", wantEffort: "max", logEffort: "max"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.EffortByModel = map[string]string{config.ModelZaiGLM53: tt.effort}
			body := map[string]any{
				"model":    "glm-5.3",
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			}
			res, err := SanitizeRequest(body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			thinking, ok := res.Body["thinking"].(map[string]any)
			if !ok || thinking["type"] != tt.wantThink {
				t.Fatalf("thinking: %v", res.Body["thinking"])
			}
			got, has := res.Body["reasoning_effort"]
			if tt.wantEffort == nil {
				if has {
					t.Fatalf("expected no reasoning_effort, got %v", got)
				}
			} else if got != tt.wantEffort {
				t.Fatalf("reasoning_effort: %v want %v", got, tt.wantEffort)
			}
			if res.Effort != tt.logEffort {
				t.Fatalf("Effort: %q want %q", res.Effort, tt.logEffort)
			}
		})
	}
}

func TestSanitizeRequest_ZaiGLM53FlashThinking(t *testing.T) {
	cfg := testConfig()
	cfg.EffortByModel = map[string]string{config.ModelZaiGLM53Flash: "off"}

	body := map[string]any{
		"model":    "gpt-4.1",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}
	res, err := SanitizeRequest(body, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Model != config.ModelZaiGLM53Flash {
		t.Fatalf("model %q want %s", res.Model, config.ModelZaiGLM53Flash)
	}
	thinking, ok := res.Body["thinking"].(map[string]any)
	if !ok || thinking["type"] != "enabled" {
		t.Fatalf("thinking: %v", res.Body["thinking"])
	}
	if got, _ := res.Body["reasoning_effort"].(string); got != "low" {
		t.Fatalf("reasoning_effort: %v want low", res.Body["reasoning_effort"])
	}
}

func TestSanitizeRequest_LegacyGLM47ResolvesToFlash(t *testing.T) {
	res, err := SanitizeRequest(map[string]any{
		"model":    "glm-4.7",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if res.Model != config.ModelZaiGLM53Flash {
		t.Fatalf("model %q want %s", res.Model, config.ModelZaiGLM53Flash)
	}
	thinking, ok := res.Body["thinking"].(map[string]any)
	if !ok || thinking["type"] != "enabled" {
		t.Fatalf("thinking: %v", res.Body["thinking"])
	}
	if _, has := res.Body["reasoning_effort"]; !has {
		t.Fatal("reasoning_effort should be set for glm-5.3-flash")
	}
}

func TestParseUsageObject(t *testing.T) {
	tests := []struct {
		name     string
		usage    map[string]any
		wantHit  uint64
		wantMiss uint64
		wantIn   uint64
		wantOut  uint64
	}{
		{
			name: "DeepSeek hit/miss",
			usage: map[string]any{
				"prompt_tokens":            1000,
				"completion_tokens":        200,
				"prompt_cache_hit_tokens":  800,
				"prompt_cache_miss_tokens": 200,
			},
			wantHit: 800, wantMiss: 200, wantIn: 1000, wantOut: 200,
		},
		{
			name: "DeepSeek alt field names",
			usage: map[string]any{
				"prompt_tokens":     1000,
				"completion_tokens": 200,
				"cache_hit_tokens":  800,
				"cache_miss_tokens": 200,
			},
			wantHit: 800, wantMiss: 200, wantIn: 1000, wantOut: 200,
		},
		{
			name: "Kimi K3 top-level cached_tokens",
			usage: map[string]any{
				"prompt_tokens":     260016,
				"completion_tokens": 16,
				"cached_tokens":     249856,
			},
			wantHit: 249856, wantMiss: 10160, wantIn: 260016, wantOut: 16,
		},
		{
			name: "Kimi K3 nested prompt_tokens_details.cached_tokens",
			usage: map[string]any{
				"prompt_tokens":     1113,
				"completion_tokens": 50,
				"prompt_tokens_details": map[string]any{
					"cached_tokens": 1024,
				},
			},
			wantHit: 1024, wantMiss: 89, wantIn: 1113, wantOut: 50,
		},
		{
			name: "Kimi full cache hit",
			usage: map[string]any{
				"prompt_tokens":     800000,
				"completion_tokens": 100,
				"cached_tokens":     800000,
			},
			wantHit: 800000, wantMiss: 0, wantIn: 800000, wantOut: 100,
		},
		{
			name: "no cache fields (classic OpenAI)",
			usage: map[string]any{
				"prompt_tokens":     500,
				"completion_tokens": 100,
			},
			wantHit: 0, wantMiss: 0, wantIn: 500, wantOut: 100,
		},
		{
			name: "Kimi cached > prompt (defensive clamp)",
			usage: map[string]any{
				"prompt_tokens":     1000,
				"completion_tokens": 100,
				"cached_tokens":     2000,
			},
			wantHit: 2000, wantMiss: 0, wantIn: 1000, wantOut: 100,
		},
		{
			name: "OpenRouter cached_tokens + cache_write_tokens",
			usage: map[string]any{
				"prompt_tokens":     1000,
				"completion_tokens": 200,
				"prompt_tokens_details": map[string]any{
					"cached_tokens":      800,
					"cache_write_tokens": 200,
				},
			},
			wantHit: 800, wantMiss: 200, wantIn: 1000, wantOut: 200,
		},
		{
			name: "OpenRouter cache_write_tokens only (cold cache)",
			usage: map[string]any{
				"prompt_tokens":     1000,
				"completion_tokens": 200,
				"prompt_tokens_details": map[string]any{
					"cache_write_tokens": 1000,
				},
			},
			wantHit: 0, wantMiss: 1000, wantIn: 1000, wantOut: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseUsageObject(tt.usage)
			if got.CacheHitTokens != tt.wantHit {
				t.Errorf("CacheHitTokens: got %d, want %d", got.CacheHitTokens, tt.wantHit)
			}
			if got.CacheMissTokens != tt.wantMiss {
				t.Errorf("CacheMissTokens: got %d, want %d", got.CacheMissTokens, tt.wantMiss)
			}
			if got.PromptTokens != tt.wantIn {
				t.Errorf("PromptTokens: got %d, want %d", got.PromptTokens, tt.wantIn)
			}
			if got.CompletionTokens != tt.wantOut {
				t.Errorf("CompletionTokens: got %d, want %d", got.CompletionTokens, tt.wantOut)
			}
		})
	}
}

func TestSanitizeRequest_CursorRequestedFieldsLogged(t *testing.T) {
	tests := []struct {
		name            string
		cursorModel     string
		bodyFields      map[string]any
		wantProvider    config.Provider
		wantProviderMod string
		wantCursorEff   string
		wantThink       string
		wantEffort      string
	}{
		{
			name:            "deepseek flash none logged while dashboard wins",
			cursorModel:     "deepseek-v41-flash-1017",
			bodyFields:      map[string]any{"reasoning_effort": "none"},
			wantProvider:    config.ProviderDeepSeek,
			wantProviderMod: config.ModelDeepSeekFlash,
			wantCursorEff:   "none",
			wantThink:       "enabled",
			wantEffort:      "high",
		},
		{
			name:            "deepseek flash low logged while dashboard wins",
			cursorModel:     "deepseek-flash",
			bodyFields:      map[string]any{"reasoning": map[string]any{"effort": "low"}},
			wantProvider:    config.ProviderDeepSeek,
			wantProviderMod: config.ModelDeepSeekFlash,
			wantCursorEff:   "low",
			wantThink:       "enabled",
			wantEffort:      "high",
		},
		{
			name:            "deepseek pro medium logged while dashboard wins",
			cursorModel:     "deepseek-v4-pro",
			bodyFields:      map[string]any{"reasoning_effort": "medium"},
			wantProvider:    config.ProviderDeepSeek,
			wantProviderMod: config.ModelDeepSeekV4Pro,
			wantCursorEff:   "medium",
			wantThink:       "enabled",
			wantEffort:      "high",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			// Dashboard settings are authoritative; Cursor's request fields are
			// logged but must not override the user's choice.
			cfg.EffortByModel = map[string]string{config.ModelDeepSeekV4Pro: "high", config.ModelDeepSeekFlash: "high"}
			cfg.ThinkingEnabledByModel = map[string]bool{config.ModelDeepSeekV4Pro: true, config.ModelDeepSeekFlash: true}
			body := map[string]any{
				"model":    tt.cursorModel,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			}
			for k, v := range tt.bodyFields {
				body[k] = v
			}
			res, err := SanitizeRequest(body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if res.CursorModel != tt.cursorModel {
				t.Fatalf("CursorModel: got %q want %q", res.CursorModel, tt.cursorModel)
			}
			if res.CursorEffort != tt.wantCursorEff {
				t.Fatalf("CursorEffort: got %q want %q", res.CursorEffort, tt.wantCursorEff)
			}
			if res.Provider != tt.wantProvider || res.Model != tt.wantProviderMod {
				t.Fatalf("provider/model: %s/%s want %s/%s", res.Provider, res.Model, tt.wantProvider, tt.wantProviderMod)
			}
			if res.ProviderThink != tt.wantThink {
				t.Fatalf("ProviderThink: got %q want %q", res.ProviderThink, tt.wantThink)
			}
			if res.Effort != tt.wantEffort {
				t.Fatalf("Effort: got %q want %q", res.Effort, tt.wantEffort)
			}
		})
	}
}

func TestSanitizeRequest_DeepSeekThinkingFallbackWhenCursorSilent(t *testing.T) {
	// No Cursor reasoning fields: the dashboard fallback still applies.
	cfg := testConfig()
	cfg.EffortByModel = map[string]string{config.ModelDeepSeekFlash: "high"}
	cfg.ThinkingEnabledByModel = map[string]bool{config.ModelDeepSeekFlash: true}
	body := map[string]any{
		"model":    "deepseek-flash",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}
	res, err := SanitizeRequest(body, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.ProviderThink != "enabled" || res.Effort != "high" {
		t.Fatalf("expected dashboard fallback enabled/high, got %q/%q", res.ProviderThink, res.Effort)
	}
	if res.CursorModel != "deepseek-flash" || res.CursorEffort != "" {
		t.Fatalf("cursor fields: model=%q effort=%q", res.CursorModel, res.CursorEffort)
	}
}

func TestSanitizeRequest_OpenRouterSort(t *testing.T) {
	tests := []struct {
		name         string
		model        string
		sort         string
		wantSort     string
		wantProvider config.Provider
	}{
		{name: "openrouter deepseek flash default", model: config.ModelOpenRouterDeepSeekV4Flash, sort: "", wantSort: "throughput", wantProvider: config.ProviderOpenRouter},
		{name: "openrouter deepseek flash custom", model: config.ModelOpenRouterDeepSeekV4Flash, sort: "latency", wantSort: "latency", wantProvider: config.ProviderOpenRouter},
		{name: "openrouter deepseek flash disabled", model: config.ModelOpenRouterDeepSeekV4Flash, sort: "disabled", wantSort: "disabled", wantProvider: config.ProviderOpenRouter},
		{name: "deepseek not affected", model: "o3-mini", sort: "throughput", wantSort: "", wantProvider: config.ProviderDeepSeek},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.OpenRouterSort = tt.sort
			if tt.sort == "" {
				cfg.OpenRouterSort = "throughput"
			}
			body := map[string]any{
				"model":    tt.model,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			}
			res, err := SanitizeRequest(body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if res.Provider != tt.wantProvider {
				t.Fatalf("provider: got %s want %s", res.Provider, tt.wantProvider)
			}
			prov, ok := res.Body["provider"].(map[string]any)
			if tt.wantSort == "" {
				if ok {
					t.Fatalf("expected no provider field, got %v", prov)
				}
				return
			}
			if !ok || prov["sort"] != tt.wantSort {
				t.Fatalf("provider.sort: got %v want %q", res.Body["provider"], tt.wantSort)
			}
		})
	}
}

func probeTool() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":       "probe",
			"parameters": map[string]any{"type": "object", "properties": map[string]any{}},
		},
	}
}

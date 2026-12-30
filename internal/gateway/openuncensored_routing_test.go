package gateway

import (
	"testing"

	"github.com/commoddity/discursive/internal/config"
)

func TestSanitizeRequest_OpenUncensoredRouting(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		body     map[string]any
		cfg      config.OpenUncensoredRouting
		wantNil  bool
		want     map[string]any
		wantProv config.Provider
	}{
		{
			name:  "injects configured strategy",
			model: config.ModelOpenUncensoredDeepSeekFlash,
			body: map[string]any{
				"model":    config.ModelOpenUncensoredDeepSeekFlash,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			},
			cfg:      config.OpenUncensoredRouting{Strategy: "cheapest"},
			wantProv: config.ProviderOpenUncensored,
			want:     map[string]any{"strategy": "cost"},
		},
		{
			name:  "request strategy wins",
			model: config.ModelOpenUncensoredGLM54,
			body: map[string]any{
				"model":    config.ModelOpenUncensoredGLM54,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
				"routing":  map[string]any{"strategy": "fastest"},
			},
			cfg:      config.OpenUncensoredRouting{Strategy: "cost"},
			wantProv: config.ProviderOpenUncensored,
			want:     map[string]any{"strategy": "throughput"},
		},
		{
			name:  "maps openrouter sort",
			model: config.ModelOpenUncensoredGLM53Flash,
			body: map[string]any{
				"model":    config.ModelOpenUncensoredGLM53Flash,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
				"provider": map[string]any{"sort": "latency"},
			},
			cfg:      config.OpenUncensoredRouting{Strategy: "cost"},
			wantProv: config.ProviderOpenUncensored,
			want:     map[string]any{"strategy": "speed"},
		},
		{
			name:  "strips host lists and fallbacks",
			model: config.ModelOpenUncensoredDeepSeekFlash,
			body: map[string]any{
				"model":    config.ModelOpenUncensoredDeepSeekFlash,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
				"routing": map[string]any{
					"strategy":        "cost",
					"only":            []any{"venice"},
					"ignore":          []any{"openrouter"},
					"allow_fallbacks": false,
				},
			},
			wantProv: config.ProviderOpenUncensored,
			want:     map[string]any{"strategy": "cost"},
		},
		{
			name:  "empty config omits routing",
			model: config.ModelOpenUncensoredDeepSeekFlash,
			body: map[string]any{
				"model":    config.ModelOpenUncensoredDeepSeekFlash,
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
			},
			wantNil:  true,
			wantProv: config.ProviderOpenUncensored,
		},
		{
			name:  "strips routing on deepseek",
			model: "deepseek-flash",
			body: map[string]any{
				"model":    "deepseek-flash",
				"messages": []any{map[string]any{"role": "user", "content": "hi"}},
				"routing":  map[string]any{"strategy": "cost"},
			},
			cfg:      config.OpenUncensoredRouting{Strategy: "cost"},
			wantNil:  true,
			wantProv: config.ProviderDeepSeek,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.OpenUncensoredRouting = tt.cfg
			res, err := SanitizeRequest(tt.body, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if res.Provider != tt.wantProv {
				t.Fatalf("provider=%s want %s", res.Provider, tt.wantProv)
			}
			got, _ := res.Body["routing"].(map[string]any)
			if tt.wantNil {
				if got != nil {
					t.Fatalf("routing=%v want omitted", got)
				}
				return
			}
			if got["strategy"] != tt.want["strategy"] || len(got) != 1 {
				t.Fatalf("routing=%v want strategy %v only", got, tt.want["strategy"])
			}
			if _, ok := res.Body["provider"]; ok {
				t.Fatal("provider object should be stripped on OpenUncensored")
			}
		})
	}
}

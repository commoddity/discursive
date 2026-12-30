package usageui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/commoddity/discursive/internal/config"
	"github.com/commoddity/discursive/internal/usage"
)

func TestReasoningEffortGetAndPut(t *testing.T) {
	dir := t.TempDir()
	store, err := usage.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	s := config.DefaultSettings()
	if err := s.EnsureGatewayKey(); err != nil {
		t.Fatal(err)
	}
	if err := config.Save(dir, s); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	live := config.NewLiveSettings(dir, loaded)

	srv := NewServer("127.0.0.1:0", store)
	srv.SetLive(live)
	srv.SetHealth(HealthInfo{
		HasMoonshotKey:       true,
		HasDeepSeekKey:       true,
		HasOpenUncensoredKey: true,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/api/reasoning-effort", srv.handleReasoningEffort)
	mux.HandleFunc("/api/thinking-enabled", srv.handleThinkingEnabled)

	t.Run("get defaults", func(t *testing.T) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/reasoning-effort", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		var resp ReasoningEffortResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if len(resp.Providers) < 2 {
			t.Fatalf("providers: %+v", resp.Providers)
		}
		foundK3 := false
		for _, p := range resp.Providers {
			for _, m := range p.Models {
				if m.ID == config.ModelKimiK3 {
					foundK3 = true
					if m.Effort != "low" {
						t.Fatalf("k3 effort %q", m.Effort)
					}
				}
			}
		}
		if !foundK3 {
			t.Fatal("missing kimi-k3")
		}
	})

	t.Run("put k3 high", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{config.ModelKimiK3: "high"})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/reasoning-effort", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		if live.EffortFor(config.ModelKimiK3) != "high" {
			t.Fatalf("live effort %q", live.EffortFor(config.ModelKimiK3))
		}
		reloaded, err := config.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if reloaded.ReasoningEffort[config.ModelKimiK3] != "high" {
			t.Fatalf("persisted %v", reloaded.ReasoningEffort)
		}
	})

	t.Run("put invalid", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{config.ModelKimiK3: "medium"})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/reasoning-effort", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status %d", w.Code)
		}
	})

	t.Run("deepseek flash thinking toggle", func(t *testing.T) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/thinking-enabled", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d", w.Code)
		}
		var resp ThinkingResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, m := range resp.Models {
			if m.ID == config.ModelDeepSeekFlash {
				found = true
				if m.Enabled {
					t.Fatal("default thinking should be off")
				}
			}
		}
		if !found {
			t.Fatal("missing deepseek-flash thinking row")
		}
	})

	t.Run("deepseek flash low effort", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{config.ModelDeepSeekFlash: "low"})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/reasoning-effort", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		if live.EffortFor(config.ModelDeepSeekFlash) != "low" {
			t.Fatalf("live effort %q", live.EffortFor(config.ModelDeepSeekFlash))
		}
	})

	t.Run("deepseek flash catalog options", func(t *testing.T) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/reasoning-effort", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d", w.Code)
		}
		var resp ReasoningEffortResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		for _, p := range resp.Providers {
			for _, m := range p.Models {
				if m.ID != config.ModelDeepSeekFlash {
					continue
				}
				want := []string{"low", "high", "max"}
				if len(m.Options) != len(want) {
					t.Fatalf("options %v want %v", m.Options, want)
				}
				for i := range want {
					if m.Options[i] != want[i] {
						t.Fatalf("options %v want %v", m.Options, want)
					}
				}
				return
			}
		}
		t.Fatal("missing deepseek-flash in reasoning-effort response")
	})

	t.Run("openuncensored thinking toggle", func(t *testing.T) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/thinking-enabled", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d", w.Code)
		}
		var resp ThinkingResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		want := map[string]bool{
			config.ModelOpenUncensoredDeepSeekFlash: false,
			config.ModelOpenUncensoredGLM53Flash:    false,
			config.ModelOpenUncensoredGLM54:         false,
		}
		for _, m := range resp.Models {
			if _, ok := want[m.ID]; !ok {
				continue
			}
			if m.Enabled {
				t.Fatalf("%s default thinking should be off", m.ID)
			}
			if m.Provider != string(config.ProviderOpenUncensored) {
				t.Fatalf("%s provider %q", m.ID, m.Provider)
			}
			delete(want, m.ID)
		}
		if len(want) != 0 {
			t.Fatalf("missing openuncensored thinking rows: %v", want)
		}
	})
}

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

func TestOpenUncensoredRoutingGetAndPut(t *testing.T) {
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
	live := config.NewLiveSettings(dir, s)
	srv := NewServer("127.0.0.1:0", store)
	srv.SetLive(live)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/openuncensored-routing", srv.handleOpenUncensoredRouting)

	t.Run("get defaults", func(t *testing.T) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/openuncensored-routing", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		var dto OURoutingDTO
		if err := json.Unmarshal(w.Body.Bytes(), &dto); err != nil {
			t.Fatal(err)
		}
		if dto.Strategy != "" {
			t.Fatalf("defaults: %+v", dto)
		}
	})

	t.Run("put cheapest", func(t *testing.T) {
		body := []byte(`{"strategy":"cheapest"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/openuncensored-routing", bytes.NewReader(body))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		got := live.OpenUncensoredRouting()
		if got.Strategy != config.OUStrategyCost {
			t.Fatalf("strategy=%q", got.Strategy)
		}
	})

	t.Run("put unknown strategy", func(t *testing.T) {
		body := []byte(`{"strategy":"turbo"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/openuncensored-routing", bytes.NewReader(body))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status %d want 400", w.Code)
		}
	})
}

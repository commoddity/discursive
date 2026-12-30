package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTripBothKeys(t *testing.T) {
	tests := []struct {
		name           string
		moonshot       string
		deepseek       string
		thaura         string
		zai            string
		openuncensored string
		wantMoonshot   bool
		wantDeepseek   bool
		wantThaura     bool
		wantZai        bool
		wantOU         bool
	}{
		{name: "both_keys", moonshot: "sk-moon-aaa", deepseek: "sk-deep-bbb", wantMoonshot: true, wantDeepseek: true},
		{name: "moonshot_only", moonshot: "sk-moon-only", wantMoonshot: true},
		{name: "deepseek_only", deepseek: "sk-deep-only", wantDeepseek: true},
		{name: "thaura_only", thaura: "sk-thaur-aaa", wantThaura: true},
		{name: "zai_only", zai: "sk-zai-ccc", wantZai: true},
		{name: "openuncensored_only", openuncensored: "ou-test-ddd", wantOU: true},
		{name: "neither"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataRoot := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dataRoot, "data"), 0o755); err != nil {
				t.Fatal(err)
			}

			s := DefaultSettings()
			if err := s.EnsureGatewayKey(); err != nil {
				t.Fatal(err)
			}
			gwBefore := s.GatewayKey
			if tt.moonshot != "" {
				if err := s.SetMoonshotKey(dataRoot, tt.moonshot); err != nil {
					t.Fatal(err)
				}
			}
			if tt.deepseek != "" {
				if err := s.SetDeepSeekKey(dataRoot, tt.deepseek); err != nil {
					t.Fatal(err)
				}
			}
			if tt.thaura != "" {
				if err := s.SetThauraKey(dataRoot, tt.thaura); err != nil {
					t.Fatal(err)
				}
			}
			if tt.zai != "" {
				if err := s.SetZaiKey(dataRoot, tt.zai); err != nil {
					t.Fatal(err)
				}
			}
			if tt.openuncensored != "" {
				if err := s.SetOpenUncensoredKey(dataRoot, tt.openuncensored); err != nil {
					t.Fatal(err)
				}
			}
			if err := Save(dataRoot, s); err != nil {
				t.Fatal(err)
			}

			loaded, err := Load(dataRoot)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.GatewayKey != gwBefore {
				t.Fatalf("gateway key changed: %q vs %q", loaded.GatewayKey, gwBefore)
			}
			if loaded.HasMoonshotKey() != tt.wantMoonshot {
				t.Fatalf("has moonshot=%v want %v", loaded.HasMoonshotKey(), tt.wantMoonshot)
			}
			if loaded.HasDeepSeekKey() != tt.wantDeepseek {
				t.Fatalf("has deepseek=%v want %v", loaded.HasDeepSeekKey(), tt.wantDeepseek)
			}
			if loaded.HasThauraKey() != tt.wantThaura {
				t.Fatalf("has thaura=%v want %v", loaded.HasThauraKey(), tt.wantThaura)
			}
			if loaded.HasZaiKey() != tt.wantZai {
				t.Fatalf("has zai=%v want %v", loaded.HasZaiKey(), tt.wantZai)
			}
			if loaded.HasOpenUncensoredKey() != tt.wantOU {
				t.Fatalf("has openuncensored=%v want %v", loaded.HasOpenUncensoredKey(), tt.wantOU)
			}

			gotM, err := loaded.GetMoonshotKey(dataRoot)
			if err != nil {
				t.Fatal(err)
			}
			gotD, err := loaded.GetDeepSeekKey(dataRoot)
			if err != nil {
				t.Fatal(err)
			}
			gotT, err := loaded.GetThauraKey(dataRoot)
			if err != nil {
				t.Fatal(err)
			}
			gotZ, err := loaded.GetZaiKey(dataRoot)
			if err != nil {
				t.Fatal(err)
			}
			gotOU, err := loaded.GetOpenUncensoredKey(dataRoot)
			if err != nil {
				t.Fatal(err)
			}
			assertOptional(t, gotM, tt.moonshot, tt.wantMoonshot)
			assertOptional(t, gotD, tt.deepseek, tt.wantDeepseek)
			assertOptional(t, gotT, tt.thaura, tt.wantThaura)
			assertOptional(t, gotZ, tt.zai, tt.wantZai)
			assertOptional(t, gotOU, tt.openuncensored, tt.wantOU)

			if tt.moonshot != "" && loaded.MoonshotKeyEncrypted != nil {
				if *loaded.MoonshotKeyEncrypted == base64.StdEncoding.EncodeToString([]byte(tt.moonshot)) {
					t.Fatal("moonshot ciphertext is plaintext base64")
				}
			}
			if tt.deepseek != "" && loaded.DeepSeekKeyEncrypted != nil {
				if *loaded.DeepSeekKeyEncrypted == base64.StdEncoding.EncodeToString([]byte(tt.deepseek)) {
					t.Fatal("deepseek ciphertext is plaintext base64")
				}
			}
			if tt.thaura != "" && loaded.ThauraKeyEncrypted != nil {
				if *loaded.ThauraKeyEncrypted == base64.StdEncoding.EncodeToString([]byte(tt.thaura)) {
					t.Fatal("thaura ciphertext is plaintext base64")
				}
			}
			if tt.zai != "" && loaded.ZaiKeyEncrypted != nil {
				if *loaded.ZaiKeyEncrypted == base64.StdEncoding.EncodeToString([]byte(tt.zai)) {
					t.Fatal("zai ciphertext is plaintext base64")
				}
			}
			if tt.openuncensored != "" && loaded.OpenUncensoredKeyEncrypted != nil {
				if *loaded.OpenUncensoredKeyEncrypted == base64.StdEncoding.EncodeToString([]byte(tt.openuncensored)) {
					t.Fatal("openuncensored ciphertext is plaintext base64")
				}
			}

			info, err := os.Stat(ConfigPath(dataRoot))
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm()&0o077 != 0 {
				t.Fatalf("config.json perms too open: %v", info.Mode())
			}
		})
	}
}

func TestRotateGatewayKey(t *testing.T) {
	s := DefaultSettings()
	if err := s.EnsureGatewayKey(); err != nil {
		t.Fatal(err)
	}
	before := s.GatewayKey
	if err := s.RotateGatewayKey(); err != nil {
		t.Fatal(err)
	}
	if s.GatewayKey == before {
		t.Fatal("gateway key did not change")
	}
	if len(s.GatewayKey) < 20 {
		t.Fatalf("rotated key too short: %q", s.GatewayKey)
	}
}

func TestLoadMissingCreatesGatewayKey(t *testing.T) {
	root := t.TempDir()
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if s.GatewayKey == "" {
		t.Fatal("expected gateway key")
	}
}

func assertOptional(t *testing.T, got *string, want string, expect bool) {
	t.Helper()
	if !expect {
		if got != nil {
			t.Fatalf("expected nil, got %q", *got)
		}
		return
	}
	if got == nil || *got != want {
		t.Fatalf("got %v want %q", got, want)
	}
}

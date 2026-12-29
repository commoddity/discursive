package config

import "testing"

func TestSyncDeepSeekThinkingSettings_legacyOff(t *testing.T) {
	effort, thinking := SyncDeepSeekThinkingSettings(
		map[string]string{ModelDeepSeekFlash: EffortOff},
		nil,
	)
	if thinking[ModelDeepSeekFlash] {
		t.Fatal("thinking should be off")
	}
	if effort[ModelDeepSeekFlash] != "high" {
		t.Fatalf("effort default when off: %q", effort[ModelDeepSeekFlash])
	}
}

func TestSyncDeepSeekThinkingSettings_storedEffortDoesNotForceThinkingOn(t *testing.T) {
	effort, thinking := SyncDeepSeekThinkingSettings(
		map[string]string{ModelDeepSeekFlash: "low"},
		map[string]bool{ModelDeepSeekFlash: false},
	)
	if thinking[ModelDeepSeekFlash] {
		t.Fatal("stored effort alone must not enable thinking")
	}
	if effort[ModelDeepSeekFlash] != "low" {
		t.Fatalf("effort: %q", effort[ModelDeepSeekFlash])
	}
}

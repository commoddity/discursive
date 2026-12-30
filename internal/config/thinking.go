package config

import "strings"

// ThinkingSpec describes one model row that uses the thinking
// {type: enabled|disabled} on/off shape. This is distinct from the
// reasoning_effort catalog (glm-5.3 / glm-5.3-flash / DeepSeek / Kimi K3).
// Models here expose a boolean thinking toggle rather than an effort selector.
type ThinkingSpec struct {
	Model    string
	Provider Provider
	Label    string
	Default  bool
}

// ThinkingEnabledCatalog is the canonical list of models with a thinking
// on/off toggle (paired with reasoning_effort in ReasoningEffortCatalog).
// Z.AI glm-5.3 family always thinks — effort only, no entry here.
func ThinkingEnabledCatalog() []ThinkingSpec {
	return []ThinkingSpec{
		{
			Model:    ModelDeepSeekV4Pro,
			Provider: ProviderDeepSeek,
			Label:    "DeepSeek V4 Pro",
			Default:  false,
		},
		{
			Model:    ModelDeepSeekFlash,
			Provider: ProviderDeepSeek,
			Label:    "DeepSeek Flash",
			Default:  false,
		},
		{
			Model:    ModelOpenUncensoredDeepSeekFlash,
			Provider: ProviderOpenUncensored,
			Label:    "DeepSeek V4.1 Flash Uncensored",
			Default:  false,
		},
		{
			Model:    ModelOpenUncensoredGLM53Flash,
			Provider: ProviderOpenUncensored,
			Label:    "GLM 5.3 Flash Uncensored",
			Default:  false,
		},
		{
			Model:    ModelOpenUncensoredGLM54,
			Provider: ProviderOpenUncensored,
			Label:    "GLM 5.4 Uncensored",
			Default:  false,
		},
	}
}

// DefaultThinkingEnabled returns a fresh map of model → thinking-enabled default.
func DefaultThinkingEnabled() map[string]bool {
	out := make(map[string]bool, len(ThinkingEnabledCatalog()))
	for _, spec := range ThinkingEnabledCatalog() {
		out[spec.Model] = spec.Default
	}
	return out
}

// NormalizeThinkingEnabledMap fills missing keys with defaults and drops
// unknown model keys.
func NormalizeThinkingEnabledMap(in map[string]bool) map[string]bool {
	out := DefaultThinkingEnabled()
	if in == nil {
		return out
	}
	for _, spec := range ThinkingEnabledCatalog() {
		if v, ok := in[spec.Model]; ok {
			out[spec.Model] = v
		}
	}
	return out
}

// SyncDeepSeekThinkingSettings migrates legacy reasoningEffort "off" into the
// thinking toggle and keeps stored effort levels for when thinking is enabled.
func SyncDeepSeekThinkingSettings(effort map[string]string, thinking map[string]bool) (map[string]string, map[string]bool) {
	thinking = NormalizeThinkingEnabledMap(thinking)
	for _, spec := range ThinkingEnabledCatalog() {
		if spec.Provider != ProviderDeepSeek && spec.Provider != ProviderOpenUncensored {
			continue
		}
		raw := ""
		if effort != nil {
			raw = strings.TrimSpace(strings.ToLower(effort[spec.Model]))
		}
		if raw == EffortOff {
			thinking[spec.Model] = false
		}
	}
	outEffort := NormalizeReasoningEffortMap(effort)
	for _, spec := range ThinkingEnabledCatalog() {
		if spec.Provider != ProviderDeepSeek && spec.Provider != ProviderOpenUncensored {
			continue
		}
		if effort != nil && strings.TrimSpace(strings.ToLower(effort[spec.Model])) == EffortOff {
			outEffort[spec.Model] = defaultEffortForModel(spec.Model)
		}
	}
	return outEffort, thinking
}

// ThinkingEnabledForMap reports whether thinking is on for a catalog model.
// Unknown models return false.
func ThinkingEnabledForMap(model string, m map[string]bool) bool {
	norm := NormalizeThinkingEnabledMap(m)
	for _, spec := range ThinkingEnabledCatalog() {
		if spec.Model == model {
			return norm[model]
		}
	}
	return false
}

func defaultEffortForModel(model string) string {
	for _, spec := range ReasoningEffortCatalog() {
		if spec.Model == model {
			return spec.Default
		}
	}
	return "high"
}

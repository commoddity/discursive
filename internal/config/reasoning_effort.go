package config

import (
	"fmt"
	"strings"
)

// Real model IDs that expose configurable thinking / reasoning_effort.
const (
	ModelKimiK3                      = "kimi-k3"
	ModelKimiK27                     = "kimi-k2.7-code"
	ModelDeepSeekV4Pro               = "deepseek-v4-pro"
	ModelDeepSeekFlash               = "deepseek-flash"
	ModelZaiGLM53                    = "glm-5.3"
	ModelZaiGLM53Flash               = "glm-5.3-flash"
	ModelOpenRouterDeepSeekV4Flash   = "deepseek/deepseek-v4.1-flash-1214"
	ModelOpenRouterDeepSeekV4Pro     = "deepseek/deepseek-v4-pro-0813"
	ModelOpenUncensoredDeepSeekFlash = "deepseek-v4.1-flash-1214-uncensored"
	ModelOpenUncensoredGLM53Flash    = "glm-5.3-flash-uncensored"
	ModelOpenUncensoredGLM54         = "glm-5.4-uncensored"
)

// EffortOff disables thinking (DeepSeek / Z.AI). Not used for Kimi (K3 and
// K2.7 Code always think).
const EffortOff = "off"

// ReasoningEffortSpec describes one model row for the usage UI / validation.
type ReasoningEffortSpec struct {
	Model    string
	Provider Provider
	Label    string
	Options  []string // allowed effort values (order = UI order)
	Default  string
}

// ReasoningEffortCatalog is the canonical list of models with configurable effort.
//
// DeepSeek options follow https://api-docs.deepseek.com/guides/thinking_mode :
// thinking on/off plus reasoning_effort low|high|max (minimal/ultra and other
// Cursor labels are compatibility aliases in NormalizeReasoningEffort).
//
// Kimi K3 options follow https://platform.kimi.ai/docs/guide/use-reasoning-effort :
// low|high|max (API default is max; product default is low for cost).
// Kimi K2.7 Code always thinks — no effort selector (not in this catalog).
//
// Z.AI glm-5.3 options follow https://docs.z.ai/guides/capabilities/thinking :
// thinking is always on (disabled is not supported); reasoning_effort
// low|high|max (default max upstream). low|medium → high, xhigh → max by
// upstream. We expose low|high|max (no "off") and default to low for cost.
func ReasoningEffortCatalog() []ReasoningEffortSpec {
	return []ReasoningEffortSpec{
		{
			Model:    ModelKimiK3,
			Provider: ProviderMoonshot,
			Label:    "Kimi K3",
			Options:  []string{"low", "high", "max"},
			Default:  "low",
		},
		{
			Model:    ModelDeepSeekV4Pro,
			Provider: ProviderDeepSeek,
			Label:    "DeepSeek V4 Pro",
			Options:  []string{"low", "high", "max"},
			Default:  "high",
		},
		{
			Model:    ModelDeepSeekFlash,
			Provider: ProviderDeepSeek,
			Label:    "DeepSeek Flash",
			Options:  []string{"low", "high", "max"},
			Default:  "high",
		},
		{
			Model:    ModelZaiGLM53,
			Provider: ProviderZai,
			Label:    "GLM-5.3",
			Options:  []string{"low", "high", "max"},
			Default:  "low",
		},
		{
			Model:    ModelZaiGLM53Flash,
			Provider: ProviderZai,
			Label:    "GLM-5.3-Flash",
			Options:  []string{"low", "high", "max"},
			Default:  "low",
		},
		{
			Model:    ModelOpenUncensoredDeepSeekFlash,
			Provider: ProviderOpenUncensored,
			Label:    "DeepSeek V4.1 Flash Uncensored",
			Options:  []string{"low", "high", "max"},
			Default:  "high",
		},
		{
			Model:    ModelOpenUncensoredGLM53Flash,
			Provider: ProviderOpenUncensored,
			Label:    "GLM 5.3 Flash Uncensored",
			Options:  []string{"low", "high", "max"},
			Default:  "high",
		},
		{
			Model:    ModelOpenUncensoredGLM54,
			Provider: ProviderOpenUncensored,
			Label:    "GLM 5.4 Uncensored",
			Options:  []string{"low", "high", "max"},
			Default:  "high",
		},
	}
}

// DefaultReasoningEffort returns a fresh map of model → default effort.
func DefaultReasoningEffort() map[string]string {
	out := make(map[string]string, len(ReasoningEffortCatalog()))
	for _, spec := range ReasoningEffortCatalog() {
		out[spec.Model] = spec.Default
	}
	return out
}

// NormalizeReasoningEffortMap fills missing keys with defaults and validates known values.
// Unknown model keys are dropped. Invalid values for known models fall back to default.
func NormalizeReasoningEffortMap(in map[string]string) map[string]string {
	out := DefaultReasoningEffort()
	if in == nil {
		return out
	}
	for _, spec := range ReasoningEffortCatalog() {
		if v, ok := in[spec.Model]; ok {
			if norm, err := NormalizeReasoningEffort(spec.Model, v); err == nil {
				out[spec.Model] = norm
			}
		}
	}
	return out
}

// NormalizeReasoningEffort validates (and for DeepSeek, remaps) effort for a known model.
func NormalizeReasoningEffort(model, effort string) (string, error) {
	effort = strings.TrimSpace(strings.ToLower(effort))
	for _, spec := range ReasoningEffortCatalog() {
		if spec.Model != model {
			continue
		}
		if isDeepSeekModel(model) || isOpenUncensoredModel(model) {
			return normalizeDeepSeekEffort(effort)
		}
		if isZaiModel(model) {
			return normalizeZaiEffort(effort)
		}
		for _, opt := range spec.Options {
			if effort == opt {
				return opt, nil
			}
		}
		return "", fmt.Errorf("invalid reasoning effort %q for %s (want %s)", effort, model, strings.Join(spec.Options, "|"))
	}
	return "", fmt.Errorf("model %q does not support configurable reasoning effort", model)
}

func isDeepSeekModel(model string) bool {
	return model == ModelDeepSeekV4Pro || model == ModelDeepSeekFlash
}

func isZaiModel(model string) bool {
	return model == ModelZaiGLM53 || model == ModelZaiGLM53Flash
}

func isOpenUncensoredModel(model string) bool {
	return model == ModelOpenUncensoredDeepSeekFlash ||
		model == ModelOpenUncensoredGLM53Flash ||
		model == ModelOpenUncensoredGLM54
}

// normalizeZaiEffort maps Z.AI effort values for glm-5.3 (always thinks):
// thinking cannot be disabled, so off/none/minimal collapse to the minimum
// effort level "low". high|max are real, medium → high, xhigh → max.
func normalizeZaiEffort(effort string) (string, error) {
	switch effort {
	case EffortOff, "none", "minimal", "low":
		return "low", nil
	case "high", "max":
		return effort, nil
	case "medium":
		return "high", nil
	case "xhigh":
		return "max", nil
	default:
		return "", fmt.Errorf("invalid reasoning effort %q for Z.AI (want low|high|max)", effort)
	}
}

// normalizeDeepSeekEffort maps DeepSeek effort values per official docs:
// low|high|max are sent upstream; minimal→low, medium|xhigh→high, ultra→max;
// none/off disables thinking.
func normalizeDeepSeekEffort(effort string) (string, error) {
	switch effort {
	case EffortOff, "none":
		return EffortOff, nil
	case "low", "high", "max":
		return effort, nil
	case "minimal":
		return "low", nil
	case "medium", "xhigh":
		return "high", nil
	case "ultra":
		return "max", nil
	default:
		return "", fmt.Errorf("invalid reasoning effort %q for DeepSeek (want off|low|high|max)", effort)
	}
}

// EffortForModel returns the configured effort for model, or the catalog default,
// or "" if the model is not in the catalog.
func EffortForModel(m map[string]string, model string) string {
	norm := NormalizeReasoningEffortMap(m)
	if v, ok := norm[model]; ok {
		return v
	}
	return ""
}

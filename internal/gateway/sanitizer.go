package gateway

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/commoddity/discursive/internal/config"
)

// SanitizeConfig controls optional sanitizer behavior.
type SanitizeConfig struct {
	ForceNonStreaming          bool
	SanitizeTools              bool
	InjectReasoningPlaceholder bool // overridden false for K3 unless explicitly set
	MaxTokensDefault           int
	MaxTokensCap               int
	ThinkingDisabled           bool              // retained for tests/compat; K2 uses EffortByModel off|on
	EffortByModel              map[string]string // real model id → effort (from app settings)
	ThinkingEnabledByModel     map[string]bool   // legacy; unused (Z.AI always thinks)
	OpenRouterSort             string            // provider.sort; empty omits sort
	OpenRouterIgnore           []string          // provider.ignore slugs
	OpenRouterMaxLatencyP90    float64           // preferred_max_latency.p90; 0 omits
	OpenUncensoredRouting      config.OpenUncensoredRouting
}

// DefaultSanitizeConfig returns product defaults.
func DefaultSanitizeConfig() SanitizeConfig {
	return SanitizeConfig{
		SanitizeTools:              true,
		InjectReasoningPlaceholder: true,
		MaxTokensDefault:           defaultMaxTokens,
		MaxTokensCap:               maxTokensCap,
		ThinkingDisabled:           true,
		EffortByModel:              config.DefaultReasoningEffort(),
		ThinkingEnabledByModel:     config.DefaultThinkingEnabled(),
		OpenRouterSort:             config.OpenRouterSort(),
		OpenRouterIgnore:           config.OpenRouterIgnore(),
		OpenRouterMaxLatencyP90:    config.OpenRouterMaxLatencyP90(),
	}
}

// SanitizeResult is the sanitized body plus resolved provider/model for T05 usage.
type SanitizeResult struct {
	Body     map[string]any
	Provider config.Provider
	Model    string
	Policy   ThinkingPolicy
	Effort   string // effective reasoning effort sent upstream (or "n/a" / "off")
	// CursorSent records request fields before sanitization so request logs can
	// show exactly what Cursor sent alongside what the upstream provider receives.
	CursorModel    string // model string Cursor sent
	CursorEffort   string // raw reasoning_effort / reasoning.effort Cursor sent
	ProviderModel  string // model string sent to the provider
	ProviderThink  string // thinking.type sent to the provider (enabled|disabled|"")
	ProviderEffort string // reasoning_effort sent to the provider ("" when omitted)
}

// SanitizeRequest applies the full sanitizer pipeline per gateway.mdc order.
func SanitizeRequest(body map[string]any, cfg SanitizeConfig) (SanitizeResult, error) {
	if body == nil {
		return SanitizeResult{}, fmt.Errorf("sanitize: nil body")
	}
	if cfg.MaxTokensDefault <= 0 {
		cfg.MaxTokensDefault = defaultMaxTokens
	}
	if cfg.MaxTokensCap <= 0 {
		cfg.MaxTokensCap = maxTokensCap
	}

	requested := stringField(body, "model")
	if requested == "" {
		return SanitizeResult{}, fmt.Errorf("sanitize: missing model")
	}
	route, err := ResolveModel(requested)
	if err != nil {
		return SanitizeResult{}, err
	}
	cursorModel := requested
	cursorEffort := rawRequestEffort(body)
	body["model"] = route.RealModel

	injectPlaceholder := cfg.InjectReasoningPlaceholder
	if route.Policy == PolicyK3 {
		injectPlaceholder = false
	}

	// Images are no longer stripped by the sanitizer for any provider.
	// Native-vision models (glm-5.3-flash) keep image_url. Other routes go
	// through the glm-4.6v describer after sanitization.
	const stripImages = false

	applyThinkingPolicy(body, route, cfg)
	applyOpenUncensoredRouting(body, route, cfg)
	applyOpenRouterRouting(body, route, cfg)

	if cfg.ForceNonStreaming {
		body["stream"] = false
		delete(body, "stream_options")
	}

	if maxCompletion, ok := body["max_completion_tokens"]; ok {
		if _, has := body["max_tokens"]; !has {
			body["max_tokens"] = maxCompletion
		}
		delete(body, "max_completion_tokens")
	}
	normalizeMaxTokens(body, cfg.MaxTokensDefault, cfg.MaxTokensCap)
	stripUnsupportedParams(body, route)

	adaptCursorResponsesRequest(body, stripImages)
	RepairToolCallIDs(body)

	toolNameMap := map[string]string{}
	if cfg.SanitizeTools {
		normalizeAndSanitizeTools(body, toolNameMap)
		sanitizeToolChoice(body, toolNameMap)
	}

	seedProbeMessageIfNeeded(body)

	if msgs, ok := body["messages"].([]any); ok {
		repairToolCallPairingInPlace(&msgs)
		for i := range msgs {
			if msg, ok := msgs[i].(map[string]any); ok {
				sanitizeMessage(msg, injectPlaceholder, toolNameMap, stripImages)
				msgs[i] = msg
			}
		}
		if stripImages && messagesContainPlaceholder(msgs) {
			msgs = prependSystemNote(msgs, imageStrippedWarning)
		}
		body["messages"] = msgs
	}

	return SanitizeResult{
		Body:           body,
		Provider:       route.Provider,
		Model:          route.RealModel,
		Policy:         route.Policy,
		Effort:         effectiveEffort(body, route),
		CursorModel:    cursorModel,
		CursorEffort:   cursorEffort,
		ProviderModel:  stringField(body, "model"),
		ProviderThink:  providerThinkingType(body),
		ProviderEffort: stringField(body, "reasoning_effort"),
	}, nil
}

// gatewayLogAttrs builds the fields identifying what Cursor sent vs what the
// upstream provider actually receives.
func (r SanitizeResult) logAttrs() []any {
	return []any{
		"provider", string(r.Provider),
		"cursor_model", r.CursorModel,
		"cursor_effort", r.CursorEffort,
		"provider_model", r.Model,
		"provider_thinking", r.ProviderThink,
		"provider_effort", r.Effort,
	}
}

// rawRequestEffort returns the reasoning effort string Cursor sent, preferring
// the top-level reasoning_effort and falling back to reasoning.effort.
func rawRequestEffort(body map[string]any) string {
	if body == nil {
		return ""
	}
	if s := strings.TrimSpace(stringField(body, "reasoning_effort")); s != "" {
		return s
	}
	if reasoning, ok := body["reasoning"].(map[string]any); ok {
		if s := strings.TrimSpace(stringField(reasoning, "effort")); s != "" {
			return s
		}
	}
	return ""
}

// providerThinkingType reports the thinking.type field sent upstream, if any.
func providerThinkingType(body map[string]any) string {
	if body == nil {
		return ""
	}
	if thinking, ok := body["thinking"].(map[string]any); ok {
		if s, ok := thinking["type"].(string); ok {
			return s
		}
	}
	return ""
}

func applyThinkingPolicy(body map[string]any, route Route, cfg SanitizeConfig) {
	requestEffort := resolveRequestEffort(body, route.RealModel)
	// Discursive dashboard controls are authoritative for every policy. Cursor's
	// per-request effort is only a fallback when the dashboard has nothing set
	// for this model (Cursor's BYOK path drops the picker value and sends its
	// catalog default, so trusting it would override the user's UI choice).
	effort := config.EffortForModel(cfg.EffortByModel, route.RealModel)
	if effort == "" {
		effort = requestEffort
	}
	switch route.Policy {
	case PolicyK3:
		delete(body, "thinking")
		if effort == "" {
			effort = "low"
		}
		body["reasoning_effort"] = effort
	case PolicyK27:
		delete(body, "reasoning_effort")
		// K2.7 Code always thinks — no thinking off, no effort selector.
		body["thinking"] = map[string]any{"type": "enabled"}
	case PolicyDeepSeek:
		// Dashboard settings are authoritative for DeepSeek. Cursor's request
		// effort is only used when the dashboard has no entry for this model
		// (effort is already set to requestEffort in that case above).
		if !deepSeekThinkingEnabled(route.RealModel, effort, "", cfg.ThinkingEnabledByModel) {
			body["thinking"] = map[string]any{"type": "disabled"}
			delete(body, "reasoning_effort")
			break
		}
		if effort == "" || effort == config.EffortOff {
			effort = config.EffortForModel(cfg.EffortByModel, route.RealModel)
			if effort == "" || effort == config.EffortOff {
				effort = "high"
			}
		}
		norm, err := config.NormalizeReasoningEffort(route.RealModel, effort)
		if err != nil || norm == config.EffortOff {
			body["thinking"] = map[string]any{"type": "disabled"}
			delete(body, "reasoning_effort")
		} else {
			body["thinking"] = map[string]any{"type": "enabled"}
			body["reasoning_effort"] = norm
		}
	case PolicyThaura:
		delete(body, "thinking")
		delete(body, "reasoning_effort")
	case PolicyZai:
		// glm-5.3 and glm-5.3-flash always think — no "thinking: disabled".
		norm, err := config.NormalizeReasoningEffort(route.RealModel, effort)
		if err != nil {
			norm = "low" // minimum thinking level as a safe fallback
		}
		body["thinking"] = map[string]any{"type": "enabled"}
		body["reasoning_effort"] = norm
	case PolicyOpenUncensored:
		// OpenUncensored: reasoning_effort none switches thinking off
		// (https://openuncensored.com/docs). UI toggle matches DeepSeek.
		delete(body, "thinking")
		if !deepSeekThinkingEnabled(route.RealModel, effort, "", cfg.ThinkingEnabledByModel) {
			body["reasoning_effort"] = "none"
			break
		}
		if effort == "" || effort == config.EffortOff {
			effort = config.EffortForModel(cfg.EffortByModel, route.RealModel)
			if effort == "" || effort == config.EffortOff {
				effort = "high"
			}
		}
		norm, err := config.NormalizeReasoningEffort(route.RealModel, effort)
		if err != nil || norm == config.EffortOff {
			body["reasoning_effort"] = "none"
		} else {
			body["reasoning_effort"] = norm
		}
	}
}

func deepSeekThinkingEnabled(model, effort, requestEffort string, thinkingByModel map[string]bool) bool {
	if requestEffort == config.EffortOff || requestEffort == "none" {
		return false
	}
	if requestEffort == "low" || requestEffort == "high" || requestEffort == "max" {
		return true
	}
	if config.ThinkingEnabledForMap(model, thinkingByModel) {
		return true
	}
	for _, spec := range config.ThinkingEnabledCatalog() {
		if spec.Model == model {
			return false
		}
	}
	if effort == config.EffortOff {
		return false
	}
	return effort == "low" || effort == "high" || effort == "max"
}

// resolveRequestEffort reads per-request effort from Cursor (reasoning_effort or
// reasoning.effort) and normalizes it when the model is in ReasoningEffortCatalog.
func resolveRequestEffort(body map[string]any, model string) string {
	if body == nil {
		return ""
	}
	if providerThinkingType(body) == "disabled" {
		if norm, err := config.NormalizeReasoningEffort(model, config.EffortOff); err == nil {
			return norm
		}
		return config.EffortOff
	}
	candidates := []string{}
	if s, ok := body["reasoning_effort"].(string); ok {
		candidates = append(candidates, s)
	}
	if reasoning, ok := body["reasoning"].(map[string]any); ok {
		if s, ok := reasoning["effort"].(string); ok {
			candidates = append(candidates, s)
		}
	}
	for _, raw := range candidates {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if norm, err := config.NormalizeReasoningEffort(model, raw); err == nil {
			return norm
		}
	}
	return ""
}

// applyOpenUncensoredRouting injects OU router preferences. Non-OU routes drop
// a leftover routing object so it is never forwarded to another provider.
// Request routing wins over config; OpenRouter provider.sort fills strategy
// when the body has none. Empty config leaves the key default in place.
func applyOpenUncensoredRouting(body map[string]any, route Route, cfg SanitizeConfig) {
	if body == nil {
		return
	}
	if route.Provider != config.ProviderOpenUncensored {
		delete(body, "routing")
		return
	}

	routing, _ := body["routing"].(map[string]any)
	if routing == nil {
		routing = map[string]any{}
	}

	if stringField(routing, "strategy") == "" {
		if pref, ok := body["provider"].(map[string]any); ok {
			if mapped := config.OUStrategyFromOpenRouterSort(stringField(pref, "sort")); mapped != "" {
				routing["strategy"] = mapped
			}
		}
	}
	if stringField(routing, "strategy") == "" && cfg.OpenUncensoredRouting.Strategy != "" {
		routing["strategy"] = cfg.OpenUncensoredRouting.Strategy
	}
	if s := stringField(routing, "strategy"); s != "" {
		if norm, err := config.NormalizeOUStrategy(s); err == nil {
			routing["strategy"] = norm
		}
	}
	// Host lists and fallbacks stay on OpenUncensored defaults.
	delete(routing, "only")
	delete(routing, "ignore")
	delete(routing, "allow_fallbacks")

	if stringField(routing, "strategy") == "" {
		delete(body, "routing")
		return
	}
	body["routing"] = map[string]any{"strategy": routing["strategy"]}
}

// applyOpenRouterRouting injects OpenRouter provider routing (sort, ignore,
// preferred_max_latency). Non-OpenRouter routes drop a leftover provider object
// so a peak-guard revert never forwards OR routing to the real provider.
func applyOpenRouterRouting(body map[string]any, route Route, cfg SanitizeConfig) {
	if body == nil {
		return
	}
	if route.Provider != config.ProviderOpenRouter {
		delete(body, "provider")
		return
	}
	pref := map[string]any{}
	if cfg.OpenRouterSort != "" {
		pref["sort"] = cfg.OpenRouterSort
	}
	if len(cfg.OpenRouterIgnore) > 0 {
		pref["ignore"] = append([]string(nil), cfg.OpenRouterIgnore...)
	}
	if cfg.OpenRouterMaxLatencyP90 > 0 {
		pref["preferred_max_latency"] = map[string]any{"p90": cfg.OpenRouterMaxLatencyP90}
	}
	if len(pref) == 0 {
		delete(body, "provider")
		return
	}
	body["provider"] = pref
}

// applyOpenRouterSession pins sticky routing to the gateway session so
// follow-up turns reuse the same OpenRouter host (warm KV cache).
func applyOpenRouterSession(body map[string]any, provider config.Provider, sessionID string) {
	if body == nil {
		return
	}
	if provider != config.ProviderOpenRouter || sessionID == "" {
		delete(body, "session_id")
		return
	}
	body["session_id"] = sessionID
}

// effectiveEffort reports the effort label for logs after policy application.
func effectiveEffort(body map[string]any, route Route) string {
	switch route.Policy {
	case PolicyK3:
		if s, ok := body["reasoning_effort"].(string); ok && s != "" {
			return s
		}
		return "low"
	case PolicyK27:
		// K2.7 Code always thinks.
		return "on"
	case PolicyDeepSeek:
		if thinking, ok := body["thinking"].(map[string]any); ok {
			if thinking["type"] == "disabled" {
				return config.EffortOff
			}
		}
		if s, ok := body["reasoning_effort"].(string); ok && s != "" {
			return s
		}
		return config.EffortOff
	case PolicyZai:
		if thinking, ok := body["thinking"].(map[string]any); ok {
			if thinking["type"] == "disabled" {
				return config.EffortOff
			}
		}
		if s, ok := body["reasoning_effort"].(string); ok && s != "" {
			return s
		}
		return config.EffortOff
	case PolicyOpenUncensored:
		if s, ok := body["reasoning_effort"].(string); ok && s != "" {
			if s == "none" {
				return config.EffortOff
			}
			return s
		}
		return config.EffortOff
	default:
		return "n/a"
	}
}

func stripUnsupportedParams(body map[string]any, route Route) {
	keys := []string{
		"temperature", "top_p", "n", "presence_penalty", "frequency_penalty",
		"logprobs", "top_logprobs", "seed", "reasoning", "parallel_tool_calls",
		"store", "metadata", "service_tier", "user", "prediction",
		"modalities", "audio", "web_search_options",
	}
	for _, k := range keys {
		delete(body, k)
	}
	switch route.Policy {
	case PolicyK27:
		delete(body, "reasoning_effort")
	case PolicyDeepSeek:
		if !isDeepSeekValidReasoningEffort(body["reasoning_effort"]) {
			delete(body, "reasoning_effort")
		}
	case PolicyThaura:
		delete(body, "reasoning_effort")
	case PolicyZai:
		// Validate reasoning_effort if present — same normalization as DeepSeek.
		if !isZaiValidReasoningEffort(body["reasoning_effort"]) {
			delete(body, "reasoning_effort")
		}
	case PolicyOpenUncensored:
		if !isOpenUncensoredValidReasoningEffort(body["reasoning_effort"]) {
			delete(body, "reasoning_effort")
		}
	}

	if rf, ok := body["response_format"].(map[string]any); ok {
		typ := stringField(rf, "type")
		if typ != "json_object" && typ != "text" {
			delete(body, "response_format")
		}
	} else if rf != nil {
		if m, ok := body["response_format"].(map[string]any); ok && stringField(m, "type") == "" {
			delete(body, "response_format")
		}
	}
}

func normalizeMaxTokens(body map[string]any, defaultVal, cap int) {
	requested := defaultVal
	if v, ok := body["max_tokens"]; ok {
		if n, ok := jsonNumberInt(v); ok {
			requested = n
		}
	}
	if requested < 1 {
		requested = 1
	}
	if requested > cap {
		requested = cap
	}
	body["max_tokens"] = requested
}

func jsonNumberInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			f, err := n.Float64()
			if err != nil {
				return 0, false
			}
			return int(f), true
		}
		return int(i), true
	default:
		return 0, false
	}
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

func mapField(m map[string]any, key string) (map[string]any, bool) {
	if m == nil {
		return nil, false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil, false
	}
	obj, ok := v.(map[string]any)
	return obj, ok
}

func arrayField(m map[string]any, key string) ([]any, bool) {
	if m == nil {
		return nil, false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil, false
	}
	arr, ok := v.([]any)
	return arr, ok
}

func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

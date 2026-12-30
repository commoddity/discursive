package config

import (
	"fmt"
	"strings"
)

// OpenUncensored routing strategies (canonical names from the OU docs).
const (
	OUStrategyDefault    = "default"
	OUStrategySpeed      = "speed"
	OUStrategyThroughput = "throughput"
	OUStrategyCost       = "cost"
	OUStrategyRandom     = "random"
)

// OpenUncensoredRouting is the persisted OU strategy. Empty Strategy omits
// routing.strategy so the key default on the credits page still applies.
// Host selection (only, ignore, fallbacks) stays on OpenUncensored defaults.
type OpenUncensoredRouting struct {
	Strategy string `json:"strategy,omitempty"`
}

// NormalizeOUStrategy maps aliases to the canonical strategy name.
// Empty input stays empty (key default). Unknown values return an error.
func NormalizeOUStrategy(raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "":
		return "", nil
	case "default", "auto", "quality":
		return OUStrategyDefault, nil
	case "speed", "latency":
		return OUStrategySpeed, nil
	case "throughput", "fastest":
		return OUStrategyThroughput, nil
	case "cost", "cheapest", "price":
		return OUStrategyCost, nil
	case "random":
		return OUStrategyRandom, nil
	default:
		return "", fmt.Errorf("unknown OpenUncensored routing strategy %q", raw)
	}
}

// OUStrategyFromOpenRouterSort maps OpenRouter provider.sort to an OU strategy.
func OUStrategyFromOpenRouterSort(sort string) string {
	switch strings.ToLower(strings.TrimSpace(sort)) {
	case "price":
		return OUStrategyCost
	case "throughput":
		return OUStrategyThroughput
	case "latency":
		return OUStrategySpeed
	default:
		return ""
	}
}

// NormalizeOpenUncensoredRouting canonicalizes a routing preference.
func NormalizeOpenUncensoredRouting(r OpenUncensoredRouting) (OpenUncensoredRouting, error) {
	strategy, err := NormalizeOUStrategy(r.Strategy)
	if err != nil {
		return OpenUncensoredRouting{}, err
	}
	return OpenUncensoredRouting{Strategy: strategy}, nil
}

// Empty reports whether no strategy is set.
func (r OpenUncensoredRouting) Empty() bool {
	return r.Strategy == ""
}

// Body returns {"strategy": ...}, or nil when unset.
func (r OpenUncensoredRouting) Body() map[string]any {
	if r.Empty() {
		return nil
	}
	return map[string]any{"strategy": r.Strategy}
}

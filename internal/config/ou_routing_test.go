package config

import "testing"

func TestNormalizeOUStrategy(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "empty", in: "", want: ""},
		{name: "auto alias", in: "auto", want: OUStrategyDefault},
		{name: "quality alias", in: "quality", want: OUStrategyDefault},
		{name: "cheapest alias", in: "cheapest", want: OUStrategyCost},
		{name: "price alias", in: "price", want: OUStrategyCost},
		{name: "fastest alias", in: "fastest", want: OUStrategyThroughput},
		{name: "latency alias", in: "latency", want: OUStrategySpeed},
		{name: "canonical throughput", in: "throughput", want: OUStrategyThroughput},
		{name: "random", in: "random", want: OUStrategyRandom},
		{name: "unknown", in: "turbo", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeOUStrategy(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestOpenUncensoredRoutingBody(t *testing.T) {
	r, err := NormalizeOpenUncensoredRouting(OpenUncensoredRouting{Strategy: "cheapest"})
	if err != nil {
		t.Fatal(err)
	}
	body := r.Body()
	if body["strategy"] != OUStrategyCost || len(body) != 1 {
		t.Fatalf("body=%v", body)
	}
	if (OpenUncensoredRouting{}).Body() != nil {
		t.Fatal("empty routing should omit body")
	}
}

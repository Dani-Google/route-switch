package cli

import "testing"

func TestResolveGatewayAddr(t *testing.T) {
	cases := []struct {
		name      string
		flagSet   bool
		flagValue string
		config    string
		want      string
	}{
		{"default flag, no config", false, ":8080", "", ":8080"},
		{"default flag, config set", false, ":8080", "127.0.0.1:19000", "127.0.0.1:19000"},
		{"explicit flag wins over config", true, "127.0.0.1:18080", "127.0.0.1:19000", "127.0.0.1:18080"},
		{"explicit flag, no config", true, ":9090", "", ":9090"},
		{"blank config ignored", false, ":8080", "  ", ":8080"},
	}
	for _, c := range cases {
		if got := resolveGatewayAddr(c.flagSet, c.flagValue, c.config); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

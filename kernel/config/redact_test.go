package config

import "testing"

func TestRedactValue(t *testing.T) {
	cases := []struct {
		key  string
		val  any
		want any
	}{
		{"site.shares.password", "supersecret", "[REDACTED]"},
		{"site.vpn.cloud.netbird.setup.key", "nb-key-123", "[REDACTED]"},
		{"api.token", "tok_xyz", "[REDACTED]"},
		{"auth.clientSecret", "sec_abc", "[REDACTED]"},
		{"site.hostname", "hab.f.krux", "hab.f.krux"},
	}
	for _, tc := range cases {
		if got := redactValue(tc.key, tc.val); got != tc.want {
			t.Errorf("redactValue(%q) = %v, want %v", tc.key, got, tc.want)
		}
	}
}

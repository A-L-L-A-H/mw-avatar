package classifier

import "testing"

func TestNormalizeDomain(t *testing.T) {
	cases := map[string]string{
		"  API.GitHub.COM. ":               "api.github.com",
		"https://rr1.googlevideo.com/path": "rr1.googlevideo.com",
		"http://router.lan:8080/status":    "router.lan",
		"":                                 "",
	}
	for input, want := range cases {
		if got := NormalizeDomain(input); got != want {
			t.Errorf("NormalizeDomain(%q) = %q; want %q", input, got, want)
		}
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		domain   string
		category string
	}{
		{"api.github.com", "Dev & Cloud"},
		{"rr4---sn.googlevideo.com", "Streaming"},
		{"graph.instagram.com", "Social"},
		{"web.whatsapp.com", "Messaging"},
		{"docs.google.com", "Productivity"},
		{"doubleclick.net", "Telemetry & Ads"},
		{"printer.lan", "Local Network"},
		{"obscure-example.org", "Unclassified"},
	}

	for _, tc := range tests {
		res := Classify(tc.domain)
		if res.Category != tc.category {
			t.Errorf("Classify(%q) category = %q; want %q", tc.domain, res.Category, tc.category)
		}
	}
}

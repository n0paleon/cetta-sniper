package generator

import "testing"

func TestRandomUserAgent(t *testing.T) {
	ua := RandomUserAgent()
	if ua == "" {
		t.Fatal("expected non-empty user agent")
	}
}

func TestRandomUserAgentDiversity(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		ua := RandomUserAgent()
		seen[ua] = true
	}
	if len(seen) < 10 {
		t.Errorf("expected at least 10 unique user agents in 100 calls, got %d", len(seen))
	}
}

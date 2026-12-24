package threadshttp

import (
	"strings"
	"testing"
)

func TestGoalTranscriptKeepsNewestEnd(t *testing.T) {
	got := goalTranscript([]string{"user", "assistant"}, []string{"go", strings.Repeat("x", 12000) + " npm test exits 0"})
	if !strings.HasPrefix(got, "[earlier turns omitted]\n\nassistant: …xxx") || !strings.HasSuffix(got, "npm test exits 0") {
		t.Fatalf("%d bytes: %.60q", len(got), got)
	}
	// The cut lands inside the pair: both halves go.
	got = goalTranscript([]string{"assistant"}, []string{"a😀" + strings.Repeat("b", 11999)})
	if want := "[earlier turns omitted]\n\nassistant: …" + strings.Repeat("b", 11999); got != want {
		t.Fatalf("split pair: %.60q", got)
	}
}

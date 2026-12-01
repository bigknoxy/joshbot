package agent

import (
	"strings"
	"testing"
)

// Issue #532: a reply claimed "20 total, 14 running" and then listed 19
// containers. The counts were the model's own arithmetic on a table it had
// read, and the arithmetic was wrong — the reader could see it before reading
// a word of the answer.
//
// The counts were wrong because nothing told the model that a count has to
// match the rows on the page, or that a total nobody can account for is not a
// total. The system prompt is the one place every reply passes through, so the
// rule belongs there rather than in the skill that happened to be loaded.
func TestCoreIdentityCountsMustAddUp(t *testing.T) {
	prompt := buildCoreIdentity()

	for _, check := range []string{
		"COUNTING RULES",
		"Count with the machine, not by eye",
		"must match the rows you show",
		"claim no total",
	} {
		if !strings.Contains(prompt, check) {
			t.Errorf("prompt lacks the counting rule containing %q", check)
		}
	}
}

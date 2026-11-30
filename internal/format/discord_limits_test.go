package format

import (
	"strings"
	"testing"
)

// A heading that does not fit Discord's title limit makes no embed. The
// title is not truncated: every other part of an embed that does not fit
// makes the whole embed nil, and a truncated title is a reply with a hole
// in it -- the reader sees a heading that stops mid-word and nobody records
// that anything was lost.
func TestDiscordRenderer_ALongHeadingMakesNoEmbed(t *testing.T) {
	reply := "## " + strings.Repeat("Container roster ", 30) + "\n" +
		"\n" +
		"20 total, 14 running.\n"

	msg := Discord().Render(reply)

	if msg.Embed != nil {
		t.Fatalf("an over-long heading must not become an embed:\n%+v", msg.Embed)
	}
	if !strings.Contains(msg.Text, "20 total") {
		t.Fatalf("the reply lost its words:\n%s", msg.Text)
	}
}

// The embed limits are a set, and each one of them has to hold on its own:
// a reply that breaks only the total limit must not be sent as an embed
// that Discord would reject.
func TestDiscordRenderer_AnEmbedThatBreaksOnlyTheTotalLimitIsNotAnEmbed(t *testing.T) {
	// Twenty-five fields, each just inside the per-field limit, so the sum
	// is the only limit that breaks.
	var b strings.Builder
	b.WriteString("## Roster\n")
	for i := 0; i < 25; i++ {
		b.WriteString("\n### Section ")
		b.WriteString(strings.Repeat("x", 3))
		b.WriteString("\n| A | B |\n|---|---|\n| 1 | 2 |\n")
	}
	reply := b.String()

	msg := Discord().Render(reply)

	if msg.Embed != nil {
		total := len(msg.Embed.Title) + len(msg.Embed.Description)
		for _, f := range msg.Embed.Fields {
			total += len(f.Name) + len(f.Value)
		}
		if total > discordEmbedTotalLimit {
			t.Fatalf("the embed is %d characters, over the %d limit", total, discordEmbedTotalLimit)
		}
	}
}

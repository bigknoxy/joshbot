package format

import (
	"strings"
	"testing"
)

// A heading inside a code fence is not a heading. The classifier and the
// builder used to be two copies of the rule, and they disagreed: a plain
// answer whose only heading-looking line was inside a fence was classified
// as structured and arrived as an embed with an empty title.
func TestDiscordRenderer_AHeadingInsideACodeFenceIsNotAHeading(t *testing.T) {
	reply := "Here is the output of the command:\n\n" +
		"```\n# not a heading\nid\n```\n\nThat is all.\n"

	msg := Discord().Render(reply)

	if msg.Embed != nil {
		t.Fatalf("a plain answer must not become an embed:\n%+v", msg.Embed)
	}
}

// Whether a long structured answer arrives as an embed must not depend on
// the heading depth the model happened to choose: a section body lands in a
// field, and a field is a quarter of the size of the description.
func TestDiscordRenderer_ALongSectionIsStillAnEmbed(t *testing.T) {
	body := strings.Repeat("The container is running and the cgroup caps are unchanged. ", 40)
	reply := "## Title\n\n### Section\n\n" + body + "\n"

	msg := Discord().Render(reply)

	if msg.Embed == nil {
		t.Fatalf("a long structured answer must still arrive as an embed:\n%s", msg.Text)
	}
	if len(msg.Embed.Fields) == 0 {
		t.Fatalf("the section was lost:\n%+v", msg.Embed)
	}
	// The section continues across fields rather than being cut short.
	all := ""
	for _, f := range msg.Embed.Fields {
		all += f.Value
	}
	if !strings.Contains(all, "cgroup caps") {
		t.Fatalf("the section's words are missing:\n%s", all)
	}
}

// Discord has no table syntax. The rows go out in a code block, which keeps
// the columns in line -- the comment above the table branch used to claim
// that without emitting one.
func TestDiscordRenderer_ATableGoesOutInACodeBlock(t *testing.T) {
	reply := "## Roster\n\n" +
		"| Name | Status | CPU |\n" +
		"|---|---|---|\n" +
		"| web-01 | running | 12%|\n"

	msg := Discord().Render(reply)
	if msg.Embed == nil {
		t.Fatalf("a structured answer should arrive as an embed:\n%s", msg.Text)
	}

	all := msg.Embed.Description
	for _, f := range msg.Embed.Fields {
		all += "\n" + f.Value
	}
	// The code block opens before the first row, so the table is *inside*
	// it: a fence that only closes the block leaves the rows outside.
	if !strings.HasPrefix(msg.Embed.Description, "```") {
		t.Fatalf("the table was not put in a code block:\n%s", all)
	}
	if !strings.Contains(all, "web-01") {
		t.Fatalf("the table's rows are missing:\n%s", all)
	}
}

// The lead-in sentence and the table must not be glued into one line.
func TestDiscordRenderer_TheLeadInAndTheTableAreOnSeparateLines(t *testing.T) {
	reply := "## Roster\n\n20 total, 14 running, 6 stopped.\n\n" +
		"| Name | Status |\n|---|---|\n| api | up |\n"

	msg := Discord().Render(reply)
	if msg.Embed == nil {
		t.Fatalf("a structured answer should arrive as an embed:\n%s", msg.Text)
	}
	if !strings.Contains(msg.Embed.Description, "stopped.\n") {
		t.Fatalf("the lead-in and the table are glued together:\n%s", msg.Embed.Description)
	}
}

// Discord reads a reply in a phone bubble as often as in a desktop window,
// so the prose is wrapped to a width a reader can scan.
func TestDiscordRenderer_LongProseIsWrapped(t *testing.T) {
	line := strings.Repeat("word ", 60)
	reply := "Here is what happened. " + strings.TrimSpace(line) + "\n"

	msg := Discord().Render(reply)

	if msg.Embed != nil {
		t.Fatalf("a plain answer should not become an embed: %+v", msg.Embed)
	}
	for _, l := range strings.Split(msg.Text, "\n") {
		if len(l) > 120 {
			t.Fatalf("a line of %d characters was not wrapped:\n%s", len(l), msg.Text)
		}
	}
}

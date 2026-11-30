package format

import (
	"strings"
	"testing"
)

func TestDiscordRenderer_AStructuredAnswerBecomesAnEmbed(t *testing.T) {
	reply := "## Proxmox Containers\n" +
		"\n" +
		"20 total, 14 running.\n" +
		"\n" +
		"### Running\n" +
		"| CTID | Name |\n" +
		"|------|------|\n" +
		"| 102 | immich |\n"

	msg := Discord().Render(reply)

	if msg.Embed == nil {
		t.Fatalf("a structured answer should arrive as an embed:\n%s", msg.Text)
	}
	if msg.Embed.Title != "Proxmox Containers" {
		t.Errorf("the embed title is %q, want %q", msg.Embed.Title, "Proxmox Containers")
	}
	if len(msg.Embed.Fields) != 1 {
		t.Fatalf("expected one field for one section, got %d: %+v", len(msg.Embed.Fields), msg.Embed.Fields)
	}
	if msg.Embed.Fields[0].Name != "Running" {
		t.Errorf("the field name is %q, want %q", msg.Embed.Fields[0].Name, "Running")
	}
	if !strings.Contains(msg.Embed.Fields[0].Value, "immich") {
		t.Errorf("the table is missing from the field:\n%s", msg.Embed.Fields[0].Value)
	}
	if !strings.Contains(msg.Embed.Description, "20 total") {
		t.Errorf("the lead-in is missing from the description:\n%s", msg.Embed.Description)
	}
}

func TestDiscordRenderer_APlainAnswerStaysAMessage(t *testing.T) {
	reply := "The container is up and the cgroup caps are unchanged."

	msg := Discord().Render(reply)

	if msg.Embed != nil {
		t.Fatalf("a plain answer should stay a message, got an embed: %+v", msg.Embed)
	}
	// The words are the reply's; the prose may be rewrapped so it fits a
	// chat window.
	if strings.Join(strings.Fields(msg.Text), " ") != reply {
		t.Fatalf("the text changed:\ngot:  %q\nwant: %q", msg.Text, reply)
	}
}

func TestDiscordRenderer_AnAnswerTooBigForAnEmbedStaysAMessage(t *testing.T) {
	// An embed cannot hold this. A truncated embed is a reply with a hole
	// in it, so it goes out as messages instead.
	var b strings.Builder
	b.WriteString("## Notes\n\n")
	for i := 0; i < 400; i++ {
		b.WriteString("a line of prose that adds up to more than an embed can hold\n\n")
	}

	msg := Discord().Render(b.String())

	if msg.Embed != nil {
		t.Fatalf("an answer too big for an embed should stay a message")
	}
}

func TestDiscordRenderer_TheTextKeepsTheCanonicalMarkdown(t *testing.T) {
	reply := "## Title\n\nBody text.\n"

	msg := Discord().Render(reply)

	if !strings.Contains(msg.Text, "## Title") {
		t.Fatalf("the canonical text was lost:\n%s", msg.Text)
	}
}

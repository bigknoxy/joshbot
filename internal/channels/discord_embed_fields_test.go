package channels

import (
	"strings"
	"testing"

	"github.com/bigknoxy/joshbot/internal/bus"
)

// A structured answer goes out as one embed with its fields -- not as a
// message and an embed, and not as an embed whose fields were dropped on the
// way. Both mistakes lose half the answer without an error anywhere.
func TestDiscordChannel_SendSendsOneEmbedWithEveryField(t *testing.T) {
	d, fake := newTestDiscordChannel(t, []string{"111"})

	reply := "## Proxmox Containers\n" +
		"\n" +
		"20 total, 14 running.\n" +
		"\n" +
		"### Running\n" +
		"| CTID | Name |\n" +
		"|------|------|\n" +
		"| 102 | immich |\n" +
		"\n" +
		"### Stopped\n" +
		"| CTID | Name |\n" +
		"|------|------|\n" +
		"| 118 | ai-groot |\n"

	err := d.Send(bus.OutboundMessage{
		Content:   reply,
		Channel:   "discord",
		ChannelID: "123",
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	embeds := fake.sentEmbeds()
	if len(embeds) != 1 {
		t.Fatalf("expected one embed, got %d", len(embeds))
	}
	// The reply goes out once. A send that carries an embed has no content
	// of its own, so any content here would be a second copy of the answer.
	for _, content := range fake.messages() {
		if content != "" {
			t.Fatalf("the reply went out as a message as well: %q", content)
		}
	}

	embed := embeds[0]
	if embed.Title != "Proxmox Containers" {
		t.Errorf("the embed title is %q, want %q", embed.Title, "Proxmox Containers")
	}
	if len(embed.Fields) != 2 {
		t.Fatalf("expected two fields, got %d: %+v", len(embed.Fields), embed.Fields)
	}
	for _, field := range embed.Fields {
		if field.Name == "" {
			t.Errorf("a field has no name: %+v", field)
		}
		if strings.TrimSpace(field.Value) == "" {
			t.Errorf("the field %q has no value", field.Name)
		}
	}
	all := ""
	for _, field := range embed.Fields {
		all += field.Name + " " + field.Value
	}
	for _, want := range []string{"Running", "Stopped", "immich", "ai-groot"} {
		if !strings.Contains(all, want) {
			t.Errorf("%q is missing from the embed fields: %q", want, all)
		}
	}
}

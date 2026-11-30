package channels

import (
	"strings"
	"testing"

	"github.com/bigknoxy/joshbot/internal/bus"
)

// A structured answer goes out as an embed, not as a wall of text.
func TestDiscordChannel_SendSendsAStructuredReplyAsAnEmbed(t *testing.T) {
	d, fake := newTestDiscordChannel(t, []string{"111"})

	err := d.Send(bus.OutboundMessage{
		Content:   "## Proxmox Containers\n\n20 total, 14 running.\n",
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
	if embeds[0].Title != "Proxmox Containers" {
		t.Errorf("the embed title is %q, want %q", embeds[0].Title, "Proxmox Containers")
	}
	if !strings.Contains(embeds[0].Description, "20 total") {
		t.Errorf("the description is missing the lead-in: %q", embeds[0].Description)
	}
}

// A plain answer stays a message: an embed for every reply turns the channel
// into a wall of boxes.
func TestDiscordChannel_SendKeepsAPlainReplyAMessage(t *testing.T) {
	d, fake := newTestDiscordChannel(t, []string{"111"})

	reply := "The container is up and the cgroup caps are unchanged."
	err := d.Send(bus.OutboundMessage{
		Content:   reply,
		Channel:   "discord",
		ChannelID: "123",
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if embeds := fake.sentEmbeds(); len(embeds) != 0 {
		t.Fatalf("a plain reply should not become an embed: %+v", embeds)
	}
	messages := fake.messages()
	if len(messages) != 1 {
		t.Fatalf("expected one message, got %d: %v", len(messages), messages)
	}
	// The words are the reply's; the prose may be rewrapped so it fits a
	// chat window.
	if strings.Join(strings.Fields(messages[0]), " ") != reply {
		t.Fatalf("the message changed: %q", messages[0])
	}
}

package channels

import (
	"strings"
	"testing"

	"github.com/bigknoxy/joshbot/internal/bus"
)

// A structured answer that is longer than one Discord message still goes out
// as an embed. The embed's own limits are larger than the message limit, and
// the renderer only builds an embed when the whole reply fits inside them, so
// the message limit is no reason to send a structured reply as a wall of
// text.
func TestDiscordChannel_SendSendsALongStructuredReplyAsAnEmbed(t *testing.T) {
	d, fake := newTestDiscordChannel(t, []string{"111"})

	var b strings.Builder
	b.WriteString("## Containers\n\n")
	for i := 0; i < 60; i++ {
		b.WriteString("row ")
		b.WriteString(strings.Repeat("x", 40))
		b.WriteString("\n\n")
	}
	reply := b.String()
	if len(reply) <= DiscordMaxMessageLen {
		t.Fatalf("the premise needs a reply over the message limit, got %d bytes", len(reply))
	}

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
	if embeds[0].Title != "Containers" {
		t.Errorf("the embed title is %q, want %q", embeds[0].Title, "Containers")
	}
}

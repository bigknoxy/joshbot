package channels

import (
	"strings"
	"testing"

	"github.com/bigknoxy/joshbot/internal/bus"
)

// A reply that is too long for one Telegram message is split, and a split
// table repeats its header row: the values in the later parts stay
// attributable to their columns. This is the non-streaming route -- the
// fallback path when streaming is off or a stream failed to land.
func TestTelegramChannel_SendSplitsALongTableAndRepeatsItsHeader(t *testing.T) {
	ch, api := newTelegramWithFakeAPI(t)

	// A narrow table with many rows: it fits the phone width, so it is
	// rendered as a block, and it is long enough to need more than one
	// message.
	var b strings.Builder
	b.WriteString("## Containers\n\n| ID | Name |\n|------|------|\n")
	for i := 0; i < 220; i++ {
		b.WriteString("| container-")
		b.WriteString(strings.Repeat("x", 3))
		b.WriteString("-")
		b.WriteString(itoa(i))
		b.WriteString(" | name-")
		b.WriteString(itoa(i))
		b.WriteString(" |\n")
	}

	err := ch.Send(bus.OutboundMessage{
		Content:   b.String(),
		Channel:   "telegram",
		ChannelID: "42",
		Metadata:  map[string]any{"parse_mode": "markdown"},
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	sent := api.sentMessages(t)
	if len(sent) < 2 {
		t.Fatalf("expected the reply to be split, got %d message(s)", len(sent))
	}

	rows := 0
	for _, text := range sent {
		if !strings.Contains(text, "container-") {
			continue
		}
		rows++
		// Every message that carries rows carries the column names too.
		for _, want := range []string{"ID", "Name"} {
			if !strings.Contains(text, want) {
				t.Fatalf("a message carries rows without the %q column:\n%s", want, text)
			}
		}
		// And the rows are rendered, not raw pipe rows. A rendered table is
		// a block whose rows do not start with a pipe; the raw table the
		// model wrote is a run of lines that all do.
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "|") {
				t.Fatalf("a message carries a raw pipe row:\n%s", text)
			}
		}
	}
	if rows < 2 {
		t.Fatalf("expected the rows to be spread over more than one message, got %d", rows)
	}
}

// A plain send is a plain send. The renderer exists for the agent's replies;
// a caller that asked for no parse mode is sending text it built itself, and
// that text must arrive byte for byte.
func TestTelegramChannel_APlainSendKeepsItsBytes(t *testing.T) {
	ch, api := newTelegramWithFakeAPI(t)

	payload := "## Heading\n\n| Name | Status |\n|------|--------|\n| api | up |\n"

	err := ch.Send(bus.OutboundMessage{
		Content:   payload,
		Channel:   "telegram",
		ChannelID: "42",
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	sent := api.sentMessages(t)
	if len(sent) != 1 {
		t.Fatalf("expected one message, got %d: %v", len(sent), sent)
	}
	if sent[0] != payload {
		t.Fatalf("the plain send was rewritten:\n got: %q\nwant: %q", sent[0], payload)
	}
}

// itoa is a small helper so the test does not need the strconv import for
// two calls.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

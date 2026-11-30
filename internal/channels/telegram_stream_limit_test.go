package channels

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bigknoxy/joshbot/internal/format"
	"gopkg.in/telebot.v3"
)

// A wide table renders into one labelled bullet per row, and the column names
// repeat in every one of them, so the text that goes on the wire is longer
// than the Markdown it came from. Telegram measures the message after
// entities parsing, so a streamed reply has to fit inside the limit *after*
// the rendering. Measuring the source instead loses the whole answer: Telegram
// rejects the oversized edit and the reader gets nothing.
func TestStreamedTableFitsTelegramAfterRendering(t *testing.T) {
	tg, ed := streamTestChannel(t, time.Nanosecond)
	s := newTestStreamer(t, tg, 7, nil)

	var b strings.Builder
	b.WriteString("| ID | Name | Host | Notes |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for i := 0; i < 55; i++ {
		fmt.Fprintf(&b, "| %d | container-%02d | 192.168.8.%d | some notes about the container |\n", i, i, i%250)
	}
	source := b.String()

	// The premise: the source fits inside one message, the rendered text does
	// not. Without that, the case below proves nothing.
	if len(source) > TelegramMaxMessageLen {
		t.Fatalf("the premise needs a source under the limit, got %d bytes", len(source))
	}
	if n := len([]rune(format.Telegram().Render(source).Text)); n <= TelegramMaxMessageLen {
		t.Fatalf("the premise needs a rendered text over the limit, got %d characters", n)
	}

	s.Delta(source)
	if !s.Finish(nil) {
		t.Fatal("Finish must report delivery")
	}

	calls := ed.snapshot()
	if len(calls) == 0 {
		t.Fatal("the stream wrote nothing")
	}

	// Every write has to fit inside Telegram's limit once the entities are
	// parsed. An oversized write is rejected whole, so the answer is lost.
	for _, c := range calls {
		if n := renderedLen(c.text); n > TelegramMaxMessageLen {
			t.Fatalf("a write of %d rendered characters exceeds Telegram's %d limit", n, TelegramMaxMessageLen)
		}
	}

	// Nothing may be lost either: every row has to survive the trip.
	all := ""
	for _, c := range calls {
		all += c.text
	}
	for i := 0; i < 55; i++ {
		name := fmt.Sprintf("container-%02d", i)
		if !strings.Contains(all, name) {
			t.Fatalf("the stream lost %s", name)
		}
	}

	// The values have to stay attributable to their columns. A table that is
	// split across messages repeats its header, so every message that
	// carries rows carries the column names too.
	parts := 0
	for _, c := range calls {
		if !c.edit {
			parts++
		}
	}
	if parts < 2 {
		t.Fatalf("the table was not split, got %d messages", parts)
	}
	for _, c := range calls {
		if !strings.Contains(c.text, "container-") {
			continue
		}
		for _, label := range []string{"ID", "Name", "Host", "Notes"} {
			if !strings.Contains(c.text, label) {
				t.Fatalf("a message carries rows without the %s column", label)
			}
		}
		// The rows have to be rendered, not raw pipe rows. A table split
		// with a blank line between the header and the rows is two blocks
		// rather than one table, and the rows come out as the pipes the
		// model wrote. Only the final writes are rendered: the interim
		// edits show the model's progress as it comes, and the last edit
		// replaces them.
		if c.mode == telebot.ModeDefault {
			continue
		}
		for _, line := range strings.Split(c.text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "|") {
				t.Fatalf("a message carries a raw pipe row:\n%s", c.text)
			}
		}
	}
}

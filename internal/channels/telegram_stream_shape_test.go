package channels

import (
	"strings"
	"testing"
	"time"
)

// The streamed reply is rendered for the phone before it goes on the wire.
// Without that rendering the reader gets the pipe-and-dash rows the model
// wrote -- the exact output this renderer exists to remove -- and nothing in
// the suite notices, because the rows are still there and the values are
// still readable.
func TestStreamedTableArrivesWithoutPipeRows(t *testing.T) {
	tg, ed := streamTestChannel(t, time.Nanosecond)
	s := newTestStreamer(t, tg, 7, nil)

	source := "## Containers\n\n" +
		"| ID | Name | Host |\n" +
		"| --- | --- | --- |\n" +
		"| 102 | immich | 192.168.8.101 |\n" +
		"| 118 | ai-groot | 192.168.8.102 |\n"

	s.Delta(source)
	if !s.Finish(nil) {
		t.Fatal("Finish must report delivery")
	}

	calls := ed.snapshot()
	if len(calls) == 0 {
		t.Fatal("the stream wrote nothing")
	}

	final := calls[len(calls)-1]
	if !final.edit {
		t.Fatal("the last write must be an edit")
	}
	if strings.Contains(final.text, "|---") || strings.Contains(final.text, "| ID |") {
		t.Fatalf("the table arrived as pipe rows:\n%s", final.text)
	}
	for _, want := range []string{"ID", "Name", "immich", "192.168.8.101"} {
		if !strings.Contains(final.text, want) {
			t.Fatalf("%q is missing from the message Telegram received:\n%s", want, final.text)
		}
	}
}

package format

import (
	"strings"
	"testing"
)

func TestCLIRenderer_TheTableStaysATable(t *testing.T) {
	reply := "| CTID | Name | OS |\n|------|------|----|\n| 102 | immich | Debian |\n"

	out := CLI().Render(reply).Text

	if out != reply {
		t.Fatalf("the terminal renders Markdown as it should; the CLI changed it:\ngot:  %q\nwant: %q", out, reply)
	}
	if !strings.Contains(out, "| CTID |") {
		t.Fatalf("the table lost its header row:\n%s", out)
	}
}

func TestCLIRenderer_ProseIsNotWrapped(t *testing.T) {
	long := strings.Repeat("word ", 30)

	out := CLI().Render(long).Text

	if strings.Contains(out, "\n") {
		t.Fatalf("the terminal wraps prose itself; the CLI wrapped it too:\n%s", out)
	}
}

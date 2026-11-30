package format

import (
	"strings"
	"testing"
)

// A table that is too long for one Telegram message is split, and the part
// that carries the rest of the rows repeats the header: without it the rows
// arrive as bare pipes and the values stop being attributable to their
// columns.
func TestTelegramTableHeader_FindsTheHeaderOfTheTableTheCutLandsIn(t *testing.T) {
	table := "| ID | Name |\n| --- | --- |\n| 1 | one |\n| 2 | two |\n\nafter the table\n"

	// A cut inside the table's rows finds the header.
	offset := strings.Index(table, "| 2 |")
	header := TelegramTableHeader(table, offset)
	if header != "| ID | Name |\n| --- | --- |" {
		t.Fatalf("the header is %q", header)
	}

	// A cut before the table finds nothing.
	if h := TelegramTableHeader(table, strings.Index(table, "after")); h != "" {
		t.Fatalf("a cut outside the table found the header %q", h)
	}

	// A cut at the very start finds nothing.
	if h := TelegramTableHeader(table, 0); h != "" {
		t.Fatalf("a cut at the start found the header %q", h)
	}
}

// The rows of a table that was already split keep pointing at the same
// header: the repeated header is a header, so the walk finds it.
func TestTelegramTableHeader_FindsTheHeaderOfAnAlreadySplitTable(t *testing.T) {
	first := "| ID | Name |\n| --- | --- |\n| 1 | one |\n"
	second := first + "| 2 | two |\n"

	header := TelegramTableHeader(second, len(first))
	if header != "| ID | Name |\n| --- | --- |" {
		t.Fatalf("the header is %q", header)
	}
}

// A table written without the outer pipes is a table too, and a cut inside
// it has to repeat its header -- otherwise the rows in the later part are
// not attributable to their columns.
func TestTelegramTableHeader_FindsTheHeaderOfATableWithoutOuterPipes(t *testing.T) {
	markdown := "ID | Name\n--- | ---\n1 | one\n2 | two\n3 | three\n"

	header := TelegramTableHeader(markdown, len("ID | Name\n--- | ---\n1 | one\n"))
	if header != "ID | Name\n--- | ---" {
		t.Fatalf("the header of a table without outer pipes is %q", header)
	}
}

package format

import (
	"strings"
	"testing"
)

// A table with a header and no rows is still a table. Returning the block
// unchanged puts the pipe-and-dash rows on the phone -- the very output the
// renderer exists to remove.
func TestTelegramRenderer_AHeaderOnlyTableIsNotLeftAsPipes(t *testing.T) {
	out := Telegram().Render("| Name | Status |\n|------|--------|\n").Text
	if strings.Contains(out, "|") {
		t.Fatalf("the table was left as pipes: %q", out)
	}
	for _, name := range []string{"Name", "Status"} {
		if !strings.Contains(out, name) {
			t.Fatalf("the column name %q is missing from %q", name, out)
		}
	}
}

// A GFM table written without the outer pipes is a table too: it has to
// arrive as a rendered block, not as the prose the model wrote.
func TestTelegramRenderer_ATableWithoutOuterPipesIsRendered(t *testing.T) {
	out := Telegram().Render("Name | Status\n--- | ---\napi | up\n").Text
	if !strings.HasPrefix(out, "```") {
		t.Fatalf("the table was not rendered as a block: %q", out)
	}
	if !strings.Contains(out, "api") || !strings.Contains(out, "up") {
		t.Fatalf("the values are missing from %q", out)
	}
	if !strings.Contains(out, "Status") {
		t.Fatalf("the column name is missing from %q", out)
	}
}

// A row with more cells than the header has would lose the cells past the
// header's count, and the reader would never know the value was dropped.
func TestTelegramRenderer_ARowWithMoreCellsThanTheHeaderKeepsThem(t *testing.T) {
	out := Telegram().Render("| Name | Status |\n|------|--------|\n| api | up | extra |\n").Text
	if !strings.Contains(out, "extra") {
		t.Fatalf("the extra cell was dropped: %q", out)
	}
}

// An indented block is code. Wrapping it would break the line the model
// wrote and collapse the spacing it aligned on, so the reader would copy
// code that does not run.
func TestTelegramRenderer_AnIndentedCodeBlockIsLeftAlone(t *testing.T) {
	code := "    result = compute(alpha_value, beta_value, gamma_value, delta_value)\n" +
		"    x = {'a': 1,  'b': 2}"
	out := Telegram().Render(code).Text
	if out != code {
		t.Fatalf("the indented code was rewritten:\n got: %q\nwant: %q", out, code)
	}
}

// An empty cell is a cell: dropping it would shift every value after it one
// column left, and the reader would read the wrong value under the wrong
// name.
func TestTelegramRenderer_AnEmptyCellInTheMiddleKeepsTheLaterValuesInPlace(t *testing.T) {
	out := Telegram().Render("| Name | State | Owner |\n|------|-------|-------|\n| api |  | ops |\n").Text

	// The owner has to sit under the owner column, not under the state
	// column: in the fixed-width block the owner value starts at the column
	// the owner header starts at.
	lines := strings.Split(out, "\n")
	header, row := "", ""
	for _, line := range lines {
		if strings.Contains(line, "Owner") && header == "" {
			header = line
		}
		if strings.Contains(line, "ops") {
			row = line
		}
	}
	if header == "" || row == "" {
		t.Fatalf("the table was not rendered as a block:\n%s", out)
	}
	if strings.Index(row, "ops") != strings.Index(header, "Owner") {
		t.Fatalf("the owner value is not under the owner column:\n%s", out)
	}
}

// A fixed-width block is rendered in a monospace font, and a monospace
// character is wider than a proportional one, so a block that fits the prose
// width does not fit the phone: the bubble gives a block around 32 columns.
func TestTelegramRenderer_AWideTableBecomesALabelledList(t *testing.T) {
	// The table is wider than the block width and narrower than the prose
	// width, so the block width is the only rule that decides its shape.
	reply := "| Name | Status |\n|---|---|\n| a-very-long-container-name | running |\n"

	out := Telegram().Render(reply).Text

	if strings.Contains(out, "```") {
		t.Fatalf("a table that does not fit the phone was rendered as a block:\n%s", out)
	}
	if !strings.Contains(out, "**Name**") || !strings.Contains(out, "running") {
		t.Fatalf("the values are missing:\n%s", out)
	}
}

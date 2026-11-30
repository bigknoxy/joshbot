package format

import (
	"strings"
	"unicode/utf8"
)

// telegramWidth is the width a Telegram reply is wrapped to. A phone shows
// roughly 42 characters; a wrapped line longer than that is a line the reader
// has to scroll sideways to read.
const telegramWidth = 42

// telegramBlockWidth is the width a fixed-width table block is allowed to
// be. A block is rendered in a monospace font, and a monospace character is
// wider than a proportional one, so a block that fits the prose width does
// not fit the phone: the bubble gives a block around 32 columns.
const telegramBlockWidth = 32

// telegramRenderer renders a reply for Telegram.
type telegramRenderer struct{}

func (telegramRenderer) Render(markdown string) Message {
	return Message{Text: renderTelegram(markdown)}
}

func (telegramRenderer) Channel() string { return "telegram" }

// Hint tells the model where its reply is going, so it can write the answer
// for that place instead of for a terminal.
//
// A reply written for a terminal is a good reply in a terminal and a bad one
// on a phone: a Markdown table arrives as a row of pipes the reader cannot
// scan, and a 200-character line arrives as six wrapped fragments. Telling
// the model the channel is cheaper than rendering the wrong shape back into
// something readable.
//
// The hint is a nudge, not a contract: the renderers are what guarantee the
// shape. A model that ignores the hint still gets a readable reply.
func (telegramRenderer) Hint() string {
	return "You are replying on Telegram, where the reader is on a phone. " +
		"Do not use Markdown tables: Telegram has no tables, and a table arrives " +
		"as unreadable rows of pipes. Prefer a short list with one item per line. " +
		"Keep lines short -- under about 60 characters -- because long lines wrap " +
		"badly on a narrow screen."
}

// renderTelegram converts canonical Markdown into something a phone can read.
//
// Three rules, in the order they matter:
//
//   - A Markdown table becomes a table Telegram can show. A narrow table
//     becomes a fixed-width block, which Telegram renders in a monospace font
//     so the columns still line up. A wide table becomes one bullet per row
//     with the real column names as labels -- a block too wide to read is
//     worse than no block at all, and "Field 3" tells the reader nothing.
//   - A heading becomes a bold line.
//   - Long prose is wrapped to a readable width.
//
// Code fences are left alone: Telegram renders a fence as code, and the
// converter downstream turns it into the markup it expects.
func renderTelegram(markdown string) string {
	blocks := splitBlocks(markdown)
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, renderBlock(block))
	}
	return strings.Join(parts, "\n\n")
}

// splitBlocks splits Markdown into blocks separated by blank lines.
//
// A fenced code block is one block however many blank lines it contains:
// splitting it would break the fence, and the code after the break would
// arrive as prose.
func splitBlocks(md string) []string {
	var blocks []string
	var current strings.Builder
	inFence := false

	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
		}
		if strings.TrimSpace(line) == "" && !inFence {
			if current.Len() > 0 {
				blocks = append(blocks, strings.TrimRight(current.String(), "\n"))
				current.Reset()
			}
			continue
		}
		if current.Len() > 0 {
			current.WriteString("\n")
		}
		current.WriteString(line)
	}
	if current.Len() > 0 {
		blocks = append(blocks, strings.TrimRight(current.String(), "\n"))
	}
	return blocks
}

// renderBlock renders one block of Markdown.
func renderBlock(block string) string {
	trimmed := strings.TrimSpace(block)
	switch {
	case isTable(block):
		return renderTable(block)
	case strings.HasPrefix(trimmed, "#"):
		return renderHeading(block)
	case strings.HasPrefix(trimmed, "```"):
		// A code fence is already what the reader wants: a monospace block
		// that keeps its own line breaks.
		return block
	case isIndentedCode(block):
		// An indented block is code too. Wrapping it would break the line
		// the model wrote and collapse the spacing it aligned on, so the
		// reader would copy code that does not run.
		return block
	default:
		return renderProse(block)
	}
}

// TelegramTableHeader returns the header and separator rows of the Markdown
// table that the cut at the given byte offset lands inside, or "" when the
// cut is not inside a table.
//
// A table that is too long for one Telegram message is split, and the part
// that carries the rest of the rows repeats the header: without it the rows
// arrive as bare pipes and the values stop being attributable to their
// columns.
func TelegramTableHeader(markdown string, offset int) string {
	if offset <= 0 || offset > len(markdown) {
		return ""
	}

	lines := strings.Split(markdown, "\n")

	// The line the cut lands after: the cut is at a line boundary, so the
	// line before it is the last line of the part that was cut off.
	cut := 0
	seen := 0
	for i, line := range lines {
		if seen+len(line)+1 > offset {
			break
		}
		seen += len(line) + 1
		cut = i + 1
	}
	if cut == 0 {
		return ""
	}

	// The cut splits a table only when the rows continue on the other side.
	if cut >= len(lines) || !isTableRow(lines[cut]) || !isTableRow(lines[cut-1]) {
		return ""
	}

	// Walk up the table block the cut landed in. A block that was itself
	// split already carries a repeated header, so the walk finds the header
	// of the table the rows belong to.
	start := cut - 1
	for start > 0 && isTableRow(lines[start-1]) {
		start--
	}

	// The table's separator is the last separator row above the cut, and the
	// header is the line right above it. Looking for the pair rather than
	// assuming the block starts with the header keeps the answer right when
	// the walk ran past the table into a line of prose that happened to
	// carry a pipe.
	sep := -1
	for i := cut - 1; i >= start; i-- {
		if isTableSeparator(lines[i]) {
			sep = i
			break
		}
	}
	if sep <= start {
		return ""
	}
	header := lines[sep-1]
	if !isTableRow(header) {
		return ""
	}
	return header + "\n" + lines[sep]
}

// isTableRow reports whether a line could be part of a Markdown table.
//
// A row has pipes in it. The outer pipes are optional -- a GFM table may be
// written as "Name | Status" over "--- | ---" -- so requiring a leading pipe
// would miss half the tables a model writes. The separator row counts: it is
// part of the table, and the header sits right above it.
func isTableRow(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	return strings.Contains(trimmed, "|")
}

// isIndentedCode reports whether a block is Markdown's indented code: a block
// whose lines start with four spaces.
func isIndentedCode(block string) bool {
	for _, line := range strings.Split(block, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		return strings.HasPrefix(line, "    ")
	}
	return false
}

// isTable reports whether a block is a Markdown table: a header row of pipes
// and a separator row of dashes.
func isTable(block string) bool {
	lines := strings.Split(block, "\n")
	if len(lines) < 2 {
		return false
	}
	// The separator row is the signal: a header row of pipes on its own is
	// prose that happens to contain a pipe, and a GFM table may be written
	// without the outer pipes ("Name | Status" over "--- | ---").
	if !isTableSeparator(lines[1]) {
		return false
	}
	header := strings.TrimSpace(lines[0])
	if header == "" || isTableSeparator(header) {
		return false
	}
	return strings.Contains(header, "|")
}

// isTableSeparator reports whether a line is a Markdown table's separator
// row: cells of dashes, with or without the outer pipes.
func isTableSeparator(line string) bool {
	sep := strings.TrimSpace(line)
	if sep == "" {
		return false
	}
	sep = strings.TrimPrefix(sep, "|")
	sep = strings.TrimSuffix(sep, "|")
	hasDash := false
	for _, r := range sep {
		switch r {
		case '|', ' ', ':':
		case '-':
			hasDash = true
		default:
			return false
		}
	}
	return hasDash
}

// renderTable renders a Markdown table for Telegram.
//
// A table narrow enough to fit a phone becomes a fixed-width block: Telegram
// renders a code fence in a monospace font, so the columns still line up and
// the reader can scan across a row. A wider table becomes one bullet per row
// with the column names as labels, because the reader has to be able to tell
// which value belongs to which column.
func renderTable(block string) string {
	lines := strings.Split(block, "\n")
	headers := parseTableRow(lines[0])
	rows := make([][]string, 0, len(lines)-2)
	for _, line := range lines[2:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rows = append(rows, parseTableRow(line))
	}
	if len(headers) == 0 {
		return block
	}
	if len(rows) == 0 {
		// A table with a header and no rows is still a table. Returning the
		// block unchanged would put the pipe-and-dash rows on the phone --
		// the very output this renderer exists to remove -- so the header is
		// rendered as the line of column names it is.
		return renderTableHeader(headers)
	}

	// The columns are sized from the widest row, not only from the header:
	// a row with more cells than the header has would otherwise lose the
	// cells past the header's count, and the reader would never know the
	// value was dropped.
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i >= len(widths) {
				widths = append(widths, 0)
			}
			if n := utf8.RuneCountInString(cell); n > widths[i] {
				widths[i] = n
			}
		}
	}

	total := 0
	for i, w := range widths {
		if i > 0 {
			total += 3 // " | "
		}
		total += w
	}
	if total <= telegramBlockWidth {
		return renderTableBlock(headers, rows, widths)
	}
	return renderTableList(headers, rows)
}

// renderTableHeader renders the column names of a table that has no rows.
func renderTableHeader(headers []string) string {
	var b strings.Builder
	for i, h := range headers {
		if i > 0 {
			b.WriteString(" · ")
		}
		b.WriteString("**" + h + "**")
	}
	return b.String()
}

// renderTableBlock renders a table as a fixed-width block: the header row, a
// rule, and the rows, each padded so the columns line up.
func renderTableBlock(headers []string, rows [][]string, widths []int) string {
	var b strings.Builder
	b.WriteString("```\n")
	b.WriteString(tableLine(headers, widths))
	b.WriteString("\n")
	b.WriteString(tableRule(widths))
	b.WriteString("\n")
	for _, row := range rows {
		b.WriteString(tableLine(row, widths))
		b.WriteString("\n")
	}
	b.WriteString("```")
	return b.String()
}

// renderTableList renders a wide table as one bullet per row, each value
// labelled with its column name.
func renderTableList(headers []string, rows [][]string) string {
	var b strings.Builder
	for _, row := range rows {
		b.WriteString("- ")
		for i, cell := range row {
			if i > 0 {
				b.WriteString(" · ")
			}
			name := ""
			if i < len(headers) {
				name = headers[i]
			}
			if name == "" {
				b.WriteString(cell)
				continue
			}
			b.WriteString("**" + name + "**:\u00a0" + cell)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// tableLine renders one row, padded to the column widths.
func tableLine(cells []string, widths []int) string {
	parts := make([]string, 0, len(widths))
	for i, w := range widths {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}
		parts = append(parts, padRight(truncate(cell, w), w))
	}
	return strings.TrimRight(strings.Join(parts, " | "), " ")
}

// tableRule renders the separator under the header row. It uses the same
// separator as the rows, so the columns line up on the screen.
func tableRule(widths []int) string {
	parts := make([]string, 0, len(widths))
	for _, w := range widths {
		parts = append(parts, strings.Repeat("-", w))
	}
	return strings.TrimRight(strings.Join(parts, " | "), " ")
}

// parseTableRow splits a Markdown table row into its cells.
//
// An empty cell is a cell: dropping it would shift every value after it one
// column left, and the reader would read the wrong value under the wrong
// name.
func parseTableRow(row string) []string {
	row = strings.TrimSpace(row)
	row = strings.TrimPrefix(row, "|")
	row = strings.TrimSuffix(row, "|")
	cells := strings.Split(row, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

// truncate cuts a cell to n runes, without splitting a rune in half.
func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}

// padRight pads a cell to a width with spaces.
func padRight(s string, width int) string {
	pad := width - utf8.RuneCountInString(s)
	if pad <= 0 {
		return s
	}
	return s + strings.Repeat(" ", pad)
}

// renderHeading renders a heading as a bold line. Telegram has six heading
// levels and no way to change the size of one, so every level becomes the
// same bold line.
func renderHeading(block string) string {
	lines := strings.Split(block, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			text := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			out = append(out, "**"+text+"**")
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// renderProse wraps prose to a readable width.
//
// A list item keeps its marker: a reply whose bullets turn into paragraphs
// is a reply the reader cannot scan. A line carrying inline markup is left
// alone: wrapping it can split a bold run in half, and half a bold run is
// literal asterisks on the phone.
func renderProse(block string) string {
	lines := strings.Split(block, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, wrapLine(line))
	}
	return strings.Join(out, "\n")
}

// wrapLine wraps one line of prose to the Telegram width, keeping any list
// marker at the front.
func wrapLine(line string) string {
	return wrapLineAt(line, telegramWidth)
}

// wrapLineAt wraps one line of prose to a given width, keeping any list
// marker at the front.
func wrapLineAt(line string, width int) string {
	if strings.TrimSpace(line) == "" {
		return line
	}
	if strings.ContainsAny(line, "*`[") {
		// Inline markup: wrapping can split a bold run or a link in half.
		return line
	}
	marker, text := splitListMarker(line)
	words := strings.Fields(text)
	if len(words) == 0 {
		return line
	}
	wrapWidth := width - utf8.RuneCountInString(marker)
	if wrapWidth < 20 {
		wrapWidth = width
	}

	var b strings.Builder
	b.WriteString(marker)
	current := words[0]
	for _, word := range words[1:] {
		if utf8.RuneCountInString(current)+1+utf8.RuneCountInString(word) > wrapWidth {
			b.WriteString(current)
			b.WriteString("\n")
			b.WriteString(strings.Repeat(" ", utf8.RuneCountInString(marker)))
			current = word
			continue
		}
		current += " " + word
	}
	b.WriteString(current)
	return b.String()
}

// splitListMarker separates a list item's marker from its text.
func splitListMarker(line string) (string, string) {
	trimmed := strings.TrimLeft(line, " ")
	indent := line[:len(line)-len(trimmed)]
	for _, marker := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(trimmed, marker) {
			return indent + marker, trimmed[len(marker):]
		}
	}
	// An ordered item: "12. " or "3. ".
	if i := strings.Index(trimmed, ". "); i > 0 && i <= 3 && allDigits(trimmed[:i]) {
		return indent + trimmed[:i+1] + " ", trimmed[i+2:]
	}
	return indent, trimmed
}

// allDigits reports whether a string is one or more digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

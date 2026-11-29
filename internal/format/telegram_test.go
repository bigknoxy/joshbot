package format

import (
	"strings"
	"testing"
)

// theRoster is the reply that started this: a Proxmox container roster with
// eight columns, sent over Telegram and read on a phone.
const theRoster = "## Proxmox Containers — 20 total, 14 running\n" +
	"\n" +
	"Running (14):\n" +
	"\n" +
	"| CTID | Name | OS | vCPU | RAM | Disk | IP | Notes |\n" +
	"|------|------|----|------|-----|------|----|----|\n" +
	"| 102 | immich | Debian | 1 | 3.6 GB | 20 GB | .101 | Photo mgmt, NAS mount |\n" +
	"| 104 | jkai | Debian | 2 | 11.7 GB | 111 GB | .136 | GPU passthrough — the big one |\n" +
	"| 118 | ai-groot | Debian | 3 | 16 GB | 40 GB | DHCP | AI workloads, cgroup-capped |\n"

func TestTelegramRenderer_KeepsTheColumnNamesOfAWideTable(t *testing.T) {
	out := Telegram().Render(theRoster).Text

	// The table must not arrive as rows of pipes.
	if strings.Contains(out, "|---") || strings.Contains(out, "| CTID |") {
		t.Fatalf("the table arrived as pipe rows:\n%s", out)
	}
	// Every column name has to survive, or the reader cannot tell which
	// value belongs to which column.
	for _, header := range []string{"CTID", "Name", "OS", "vCPU", "RAM", "Disk", "IP", "Notes"} {
		if !strings.Contains(out, header) {
			t.Errorf("the column name %q is missing from:\n%s", header, out)
		}
	}
	// And so do the values.
	for _, value := range []string{"immich", "Debian", "3.6 GB", "Photo mgmt"} {
		if !strings.Contains(out, value) {
			t.Errorf("the value %q is missing from:\n%s", value, out)
		}
	}
}

func TestTelegramRenderer_ARowOfAWideTableIsOneBullet(t *testing.T) {
	out := Telegram().Render(theRoster).Text

	bullets := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "- ") {
			bullets++
		}
	}
	// The roster has three container rows.
	if bullets != 3 {
		t.Fatalf("expected one bullet per row (3), got %d:\n%s", bullets, out)
	}
}

func TestTelegramRenderer_ANarrowTableStaysAFixedWidthBlock(t *testing.T) {
	table := "| Name | State |\n|------|-------|\n| api | up |\n| db | up |\n"

	out := Telegram().Render(table).Text

	if !strings.HasPrefix(out, "```") {
		t.Fatalf("a narrow table should stay a fixed-width block:\n%s", out)
	}
	if !strings.Contains(out, "Name") || !strings.Contains(out, "State") {
		t.Fatalf("the header row is missing:\n%s", out)
	}
	// The columns have to line up: the separator has to sit in the same
	// column on every row.
	lines := strings.Split(strings.Trim(out, "`\n"), "\n")
	positions := map[int]bool{}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		positions[strings.Index(line, "|")] = true
	}
	if len(positions) != 1 {
		t.Fatalf("the rows do not line up (separator at %d different columns):\n%s", len(positions), out)
	}
}

func TestTelegramRenderer_AnEmptyCellIsStillACell(t *testing.T) {
	table := "| Name | State | Owner |\n|------|-------|-------|\n| api | up | |\n"

	out := Telegram().Render(table).Text

	// The value after the empty cell must still be under its own name.
	if !strings.Contains(out, "Name") || !strings.Contains(out, "Owner") {
		t.Fatalf("a column name is missing:\n%s", out)
	}
	if strings.Count(out, "api") != 1 {
		t.Fatalf("the row is not intact:\n%s", out)
	}
}

func TestTelegramRenderer_AHeadingBecomesABoldLine(t *testing.T) {
	out := Telegram().Render("## Proxmox Containers\n").Text

	if strings.TrimSpace(out) != "**Proxmox Containers**" {
		t.Fatalf("a heading should become a bold line, got:\n%s", out)
	}
}

func TestTelegramRenderer_ProseIsWrappedToAReadableWidth(t *testing.T) {
	long := "The container is configured with three cores and sixteen gigabytes of memory, " +
		"but the cgroup caps limit it to a quarter of a core in practice, which is worth " +
		"knowing before anything is scheduled onto it."

	out := Telegram().Render(long).Text

	for _, line := range strings.Split(out, "\n") {
		if len(line) > telegramWidth {
			t.Errorf("a wrapped line is %d characters wide, over the %d limit: %q",
				len(line), telegramWidth, line)
		}
	}
	// The prose survives the wrapping: the words are all still there.
	flat := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(flat, "quarter of a core") {
		t.Errorf("the prose was lost in the wrapping:\n%s", out)
	}
}

func TestTelegramRenderer_AListKeepsItsBullets(t *testing.T) {
	out := Telegram().Render("- proxmox — what I just used\n- github — GitHub CLI patterns\n").Text

	for _, bullet := range []string{"- proxmox", "- github"} {
		if !strings.Contains(out, bullet) {
			t.Errorf("the bullet %q is missing:\n%s", bullet, out)
		}
	}
}

func TestTelegramRenderer_CodeFenceSurvivesBlankLines(t *testing.T) {
	code := "```bash\njoshbot agent -m \"hi\"\n\njoshbot status\n```"

	out := Telegram().Render(code).Text

	if !strings.Contains(out, "```bash") || !strings.Contains(out, "joshbot status") {
		t.Fatalf("the code fence was broken:\n%s", out)
	}
	if strings.Count(out, "```") != 2 {
		t.Fatalf("the fence is not closed:\n%s", out)
	}
}

func TestTelegramRenderer_InlineMarkupIsNotSplitInHalf(t *testing.T) {
	out := Telegram().Render("The **cpu.max** setting is 250000/100000 and the **cpu.weight** is 20, " +
		"which is the real limit on those three cores for anything scheduled onto that container.\n").Text

	if strings.Contains(out, "**cpu.max** setting") == false {
		t.Fatalf("the bold run was split:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Count(line, "**")%2 != 0 {
			t.Errorf("a line ends with half a bold run: %q", line)
		}
	}
}

func TestTelegramRenderer_PlainTextIsUnchanged(t *testing.T) {
	plain := "The container is up."

	if out := Telegram().Render(plain).Text; out != plain {
		t.Fatalf("plain prose should not change:\ngot:  %q\nwant: %q", out, plain)
	}
}

func TestTelegramRenderer_AnUnknownChannelKeepsTheCanonicalText(t *testing.T) {
	canonical := "# Title\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"

	out := For("carrier-pigeon").Render(canonical).Text

	if out != canonical {
		t.Fatalf("an unknown channel should get the canonical text:\ngot:  %q\nwant: %q", out, canonical)
	}
}

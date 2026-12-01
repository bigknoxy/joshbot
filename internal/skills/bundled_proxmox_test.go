package skills

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const proxmoxCountingSection = "## Counting Resources"

// proxmoxCountingCommand pulls the command the Proxmox skill documents out of
// the skill body.
//
// The command is read from the skill rather than copied into the test, because
// a copy proves nothing: the two would drift, and the skill would keep
// telling the model to count rows by hand while the test counted them
// correctly.
func proxmoxCountingCommand(t *testing.T, body string) string {
	t.Helper()

	idx := strings.Index(body, proxmoxCountingSection)
	if idx < 0 {
		t.Fatalf("the Proxmox skill has no %q section", proxmoxCountingSection)
	}
	rest := body[idx:]

	start := strings.Index(rest, "```bash")
	if start < 0 {
		t.Fatalf("the %s section has no bash block", proxmoxCountingSection)
	}
	rest = rest[start+len("```bash"):]

	end := strings.Index(rest, "```")
	if end < 0 {
		t.Fatalf("the bash block in %s is not closed", proxmoxCountingSection)
	}
	command := strings.TrimSpace(rest[:end])

	if !strings.Contains(command, "pct list") {
		t.Fatalf("the counting command does not count the guest list: %s", command)
	}
	return command
}

// proxmoxCountingProgram pulls the awk program out of the counting command,
// so the same program can be run against the other tables the skill claims it
// works on.
func proxmoxCountingProgram(t *testing.T, command string) string {
	t.Helper()

	start := strings.Index(command, "awk ")
	if start < 0 {
		t.Fatalf("the counting command has no awk program: %s", command)
	}
	rest := command[start+len("awk "):]

	quote := strings.Index(rest, "'")
	if quote < 0 {
		t.Fatalf("the counting command's awk program is not quoted: %s", command)
	}
	rest = rest[quote+1:]

	end := strings.Index(rest, "'")
	if end < 0 {
		t.Fatalf("the counting command's awk program is not closed: %s", command)
	}
	return rest[:end]
}

// TestProxmoxSkillCountsTotalsFromTheCommandOutput runs the counting command
// the Proxmox skill documents, against the tables `pct list` and `qm list`
// really print.
//
// Issue #532 was a reply that said "20 total, 14 running" and listed 19
// containers. The counts came from the model counting rows of `pct list` by
// eye, and the arithmetic was wrong. The skill's answer is a command that
// counts, so the test runs that command and checks the totals it prints — a
// count the model reads is a count it cannot get wrong.
//
// The fake `pct` stands in for the Proxmox binary: it prints a fixture and
// ignores its arguments, exactly as the real one prints a table.
func TestProxmoxSkillCountsTotalsFromTheCommandOutput(t *testing.T) {
	skipWithoutPOSIXShell(t)

	command := proxmoxCountingCommand(t, proxmoxSkillBody(t))

	t.Run("the documented command counts the container list", func(t *testing.T) {
		binDir := t.TempDir()
		writeFakePVE(t, binDir, "pct", pctListFixture(14, 6))

		out, code := runShell(t, command, binDir)
		if code != 0 {
			t.Fatalf("the documented counting command failed: %d\n%s", code, out)
		}

		assertLines(t, out, []string{
			"containers running: 14",
			"containers stopped: 6",
			"containers total: 20",
		})
	})

	// The skill says the same command works for `qm list`, whose status
	// column is the last one and is spelled in capitals.
	t.Run("the same program counts the VM list", func(t *testing.T) {
		program := proxmoxCountingProgram(t, command)

		out, code := runAwk(t, program, "VMs", qmListFixture(2, 1))
		if code != 0 {
			t.Fatalf("the counting program failed: %d\n%s", code, out)
		}

		assertLines(t, out, []string{
			"VMs running: 2",
			"VMs stopped: 1",
			"VMs total: 3",
		})
	})

	// And it works on a table the skill does not name, because it finds the
	// status column itself.
	t.Run("the same program counts any table with a status column", func(t *testing.T) {
		program := proxmoxCountingProgram(t, command)

		out, code := runAwk(t, program, "guests", pveshResourcesFixture())
		if code != 0 {
			t.Fatalf("the counting program failed: %d\n%s", code, out)
		}

		assertLines(t, out, []string{
			"guests running: 2",
			"guests stopped: 1",
			"guests total: 3",
		})
	})
}

// A count that is wrong is worse than no count: a list command that failed
// must not be reported as an empty cluster.
func TestProxmoxSkillCountingCommandFailsRatherThanGuesses(t *testing.T) {
	skipWithoutPOSIXShell(t)

	command := proxmoxCountingCommand(t, proxmoxSkillBody(t))
	program := proxmoxCountingProgram(t, command)

	t.Run("no table at all", func(t *testing.T) {
		out, code := runAwk(t, program, "guests", "")
		if code == 0 {
			t.Fatalf("counting an empty output succeeded and printed:\n%s", out)
		}
		if !strings.Contains(out, "returned no table") {
			t.Errorf("the failure does not say the list command returned no table:\n%s", out)
		}
		if strings.Contains(out, "total: 0") {
			t.Errorf("a failed list command was reported as a total of zero:\n%s", out)
		}
	})

	t.Run("a table with no status column", func(t *testing.T) {
		out, code := runAwk(t, program, "guests", "vmid  name\n----  ----\n100   web\n")
		if code == 0 {
			t.Fatalf("counting a table with no status column succeeded and printed:\n%s", out)
		}
		if !strings.Contains(out, "no status column") {
			t.Errorf("the failure does not say the table has no status column:\n%s", out)
		}
		if strings.Contains(out, "total: 0") {
			t.Errorf("a table with no status column was reported as a total of zero:\n%s", out)
		}
	})
}

// The skill also has to say what to do when the rows cannot be accounted for:
// report how many rows are being shown and claim no total.
func TestProxmoxSkillSaysWhenNotToClaimATotal(t *testing.T) {
	body := proxmoxSkillBody(t)

	for _, check := range []string{
		"Quote those numbers rather than counting the rows yourself",
		"must add up to it",
		"claim no total",
	} {
		if !strings.Contains(body, check) {
			t.Errorf("the Proxmox skill lacks the counting rule containing %q", check)
		}
	}
}

// proxmoxSkillBody reads the Proxmox skill out of the binary, the way the
// agent reads it.
func proxmoxSkillBody(t *testing.T) string {
	t.Helper()

	loader, err := NewLoader(t.TempDir())
	if err != nil {
		t.Fatalf("NewLoader: %v", err)
	}
	if err := loader.Discover(); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	body, err := loader.LoadFullSkillContent(context.Background(), "proxmox")
	if err != nil {
		t.Fatalf("LoadFullSkillContent: %v", err)
	}
	if strings.TrimSpace(body) == "" {
		t.Fatal("the Proxmox skill's content is empty, so nothing was embedded")
	}
	return body
}

// skipWithoutPOSIXShell skips a test that needs a POSIX shell and awk.
func skipWithoutPOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the counting command is a POSIX shell pipeline")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no POSIX shell available")
	}
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("no awk available")
	}
}

// runShell runs a shell command with the fake Proxmox binaries first on the
// PATH, and returns its combined output and its exit code.
func runShell(t *testing.T, command, binDir string) (string, int) {
	t.Helper()

	cmd := exec.Command("sh", "-c", command)
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return string(out), exit.ExitCode()
		}
		t.Fatalf("run the command: %v", err)
	}
	return string(out), 0
}

// runAwk runs the counting program over a table.
func runAwk(t *testing.T, program, what, table string) (string, int) {
	t.Helper()

	cmd := exec.Command("awk", "-v", "what="+what, program)
	cmd.Stdin = strings.NewReader(table)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return string(out), exit.ExitCode()
		}
		t.Fatalf("run the counting program: %v", err)
	}
	return string(out), 0
}

// assertLines checks that the output holds exactly the wanted lines, in any
// order: awk does not promise the order of an array's keys.
func assertLines(t *testing.T, out string, want []string) {
	t.Helper()

	got := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		got[strings.TrimSpace(line)] = true
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("the counting command did not print %q; it printed:\n%s", w, out)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the counting command printed %d lines, want %d:\n%s", len(got), len(want), out)
	}
}

// writeFakePVE writes a stand-in for a Proxmox binary that prints the given
// table and ignores its arguments.
func writeFakePVE(t *testing.T, dir, name, output string) {
	t.Helper()
	script := "#!/bin/sh\ncat <<'PVE_EOF'\n" + output + "PVE_EOF\n"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake %s: %v", name, err)
	}
}

// pctListFixture renders the table `pct list` prints: VMID, Status, Lock,
// Name.
func pctListFixture(running, stopped int) string {
	var b strings.Builder
	b.WriteString("      VMID       Status     Lock    Name\n")
	b.WriteString("-------- -----           --- --------\n")
	id := 100
	for i := 0; i < running; i++ {
		fmt.Fprintf(&b, "       %d %-10s %10s ct-%d\n", id, "running", "-", id)
		id++
	}
	for i := 0; i < stopped; i++ {
		fmt.Fprintf(&b, "       %d %-10s %10s ct-%d\n", id, "stopped", "-", id)
		id++
	}
	return b.String()
}

// qmListFixture renders the table `qm list` prints: VMID, NAME, TYPE, MEM,
// BOOTDISK, PID, STATUS. The stopped VM has no pid and one name carries a
// space, because the status is the last column of a row whose earlier columns
// are not fixed width.
func qmListFixture(running, stopped int) string {
	var b strings.Builder
	b.WriteString("      VMID NAME                 TYPE     MEM(MB)    BOOTDISK(GB) PID        STATUS\n")
	b.WriteString("--------- --------------------  -------- ---------- ------------- ---------\n")
	id := 200
	for i := 0; i < running; i++ {
		fmt.Fprintf(&b, "       %d %-20s %-8s %10s %13s %10s %s\n",
			id, fmt.Sprintf("vm-%d", id), "qemu", "2048", "32.00", fmt.Sprintf("%d", 1000+id), "running")
		id++
	}
	for i := 0; i < stopped; i++ {
		fmt.Fprintf(&b, "       %d %-20s %-8s %10s %13s %10s %s\n",
			id, "vm web", "qemu", "4096", "64.00", "", "stopped")
		id++
	}
	return b.String()
}

// pveshResourcesFixture renders the table `pvesh get /cluster/resources`
// prints, whose columns are named in lower case and whose status column sits
// in the middle.
func pveshResourcesFixture() string {
	var b strings.Builder
	b.WriteString("vmid  type  node   status    maxmem\n")
	b.WriteString("----  ----  -----  ------  -------\n")
	b.WriteString("100   lxc   pve1   running    1024\n")
	b.WriteString("101   lxc   pve1   running    1024\n")
	b.WriteString("200   qemu  pve1   stopped    2048\n")
	return b.String()
}

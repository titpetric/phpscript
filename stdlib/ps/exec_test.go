package ps_test

import (
	"strings"
	"testing"
)

func TestExecReturnsTheLastLine(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$lines = [];
$code = -1;
$last = exec('printf "a\nb\n"', $lines, $code);
echo "[", $last, "][", count($lines), "][", $lines[0], ",", $lines[1], "][", $code, "]";`)
	if want := "[b][2][a,b][0]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestExecAppendsToTheArray(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$lines = ["kept"];
exec('printf "a\n"', $lines);
echo implode(",", $lines);`)
	if want := "kept,a"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestExecReportsTheExitStatus(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$code = -1;
$last = exec('exit 3', $lines, $code);
echo "[", $last, "][", $code, "]";`)
	if want := "[][3]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestExecTrimsEachLine(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$padded = [];
exec('printf "a  \t\nb\n"', $padded);
$empty = [];
exec('true', $empty);
echo "[", implode("|", $padded), "][", count($empty), "]";`)
	if want := "[a|b][0]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestSystemWritesAsItArrives(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$code = -1;
$last = system('printf "a\nb\n"', $code);
echo "[", $last, "][", $code, "]";`)
	if want := "a\nb\n[b][0]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestPassthruWritesBytesThrough(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$code = -1;
$value = passthru('printf "a \n"', $code);
echo "[", ($value === null ? "null" : "value"), "][", $code, "]";
$lines = [];
exec('printf "a \n"', $lines);
echo "[", $lines[0], "]";`)
	if want := "a \n[null][0][a]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestShellExecReturnsEverything(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
$text = shell_exec('printf "x\ny\n"');
$quiet = shell_exec('true');
echo "[", $text, "][", ($quiet === null ? "null" : "value"), "]";`)
	if want := "[x\ny\n][null]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestCommandsRefuseAnEmptyCommandLine(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php
echo "[", (exec("") === false ? "false" : "other"), "]";
echo "[", (system("") === false ? "false" : "other"), "]";
echo "[", (passthru("") === false ? "false" : "other"), "]";
echo "[", (shell_exec("") === null ? "null" : "other"), "]";`)
	if want := "[false][false][false][null]"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestCommandsRunThroughTheShell(t *testing.T) {
	t.Parallel()
	out := runPExec(t, "", `<?php echo shell_exec('printf "b\na\n" | sort | tr -d "\n"');`)
	if want := "ab"; strings.TrimSpace(out) != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

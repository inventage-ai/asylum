package container

import (
	"os"
	"slices"
	"testing"
)

// A session is interactive only when stdin and stdout are both terminals. With
// stdout redirected to a file asylum must not ask Docker for a TTY, because the
// file would get terminal formatting and prompts nobody can answer (issue #58).
func TestExecArgsNoTTYWhenStdoutRedirected(t *testing.T) {
	// /dev/null is a character device, so the stdin check sees a terminal.
	stdin, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer stdin.Close()
	stdout, err := os.CreateTemp(t.TempDir(), "asylum-out")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	defer stdout.Close()

	oldIn, oldOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = stdin, stdout
	t.Cleanup(func() { os.Stdin, os.Stdout = oldIn, oldOut })

	got := ExecArgs(ExecOpts{ContainerName: "probe", Mode: ModeShell})
	if slices.Contains(got, "-it") {
		t.Fatalf("ExecArgs() = %v, gave Docker a TTY although stdout is a file; want -i", got)
	}
	if !slices.Contains(got, "-i") {
		t.Fatalf("ExecArgs() = %v, want -i", got)
	}
}

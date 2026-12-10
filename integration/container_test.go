//go:build integration

package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectDirectoryMount(t *testing.T) {
	ensureBaseImage(t)
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "hello.txt"), []byte("integration-test"), 0644); err != nil {
		t.Fatal(err)
	}

	// Single container: verify both mount content and working directory
	out := dockerRunWithProjectDir(t, tmp, `echo "CONTENT=$(cat hello.txt)" && echo "PWD=$(pwd)"`)
	results := parseKeyValues(out)

	if v := results["CONTENT"]; v != "integration-test" {
		t.Errorf("file content = %q, want \"integration-test\"", v)
	}
	if v := results["PWD"]; v != tmp {
		t.Errorf("pwd = %q, want %q", v, tmp)
	}
}

// Simulates a runtime that starts exec sessions with umask 0000 by starting
// zsh from a parent that has it.
func TestSessionUmask(t *testing.T) {
	ensureBaseImage(t)

	script := strings.Join([]string{
		`echo ZSHENV_LINES=$(wc -l < ~/.zshenv)`,
		`(umask 000; zsh -c 'echo USER=$(umask)')`,
		`sudo -H sh -c 'umask 000; exec zsh -c "echo ROOT=\$(umask)"'`,
		`(umask 077; zsh -c 'echo KEPT=$(umask)')`,
		`zsh -c 'echo STATUS=$?'`,
		`rm -rf ~/.oh-my-zsh/cache/completions`,
		`(umask 000; zsh -i -c 'echo OMZ=$(stat -c %a ~/.oh-my-zsh/cache/completions)')`,
	}, "; ")

	results := parseKeyValues(dockerRun(t, script))

	for key, want := range map[string]string{
		"ZSHENV_LINES": "1",
		"USER":         "022",
		"ROOT":         "022",
		"KEPT":         "077",
		"STATUS":       "0",
		"OMZ":          "755",
	} {
		if v := results[key]; v != want {
			t.Errorf("%s = %q, want %q", key, v, want)
		}
	}
}

package jail

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareJailZdotdir(t *testing.T) {
	zdotdir, err := prepareJailZdotdir()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(zdotdir) })

	if !strings.HasPrefix(filepath.Base(zdotdir), "oym-ai-jail-zsh-") {
		t.Fatalf("unexpected tempdir name %q", zdotdir)
	}

	info, err := os.Stat(zdotdir)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("zdotdir mode = %o, want 700", got)
	}

	rcPath := filepath.Join(zdotdir, ".zshrc")
	rcInfo, err := os.Stat(rcPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := rcInfo.Mode().Perm(); got != 0o600 {
		t.Fatalf(".zshrc mode = %o, want 600", got)
	}

	content, err := os.ReadFile(rcPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != jailZshrc {
		t.Fatal(".zshrc content does not match generated jail zshrc")
	}
}

func TestJailZshrcIsSelfContained(t *testing.T) {
	for _, want := range []string{
		`$ZDOTDIR/.zsh_history`,
		`$ZDOTDIR/.zcompdump`,
		`[jail]`,
	} {
		if !strings.Contains(jailZshrc, want) {
			t.Errorf("jail zshrc does not contain %q", want)
		}
	}

	for _, forbidden := range []string{"source", "$HOME", "~/.zshrc", "oh-my-zsh", "fnm"} {
		if strings.Contains(jailZshrc, forbidden) {
			t.Errorf("jail zshrc contains forbidden user startup reference %q", forbidden)
		}
	}
}

func TestApplyJailShellEnv(t *testing.T) {
	zdotdir := filepath.Join(t.TempDir(), "zdotdir")
	for _, key := range []string{"ZDOTDIR", "HISTFILE", "ZSH_COMPDUMP"} {
		t.Setenv(key, "original")
	}

	if err := applyJailShellEnv(zdotdir); err != nil {
		t.Fatal(err)
	}

	if got := os.Getenv("ZDOTDIR"); got != zdotdir {
		t.Errorf("ZDOTDIR = %q, want %q", got, zdotdir)
	}
	if want := filepath.Join(zdotdir, ".zsh_history"); os.Getenv("HISTFILE") != want {
		t.Errorf("HISTFILE = %q, want %q", os.Getenv("HISTFILE"), want)
	}
	if want := filepath.Join(zdotdir, ".zcompdump"); os.Getenv("ZSH_COMPDUMP") != want {
		t.Errorf("ZSH_COMPDUMP = %q, want %q", os.Getenv("ZSH_COMPDUMP"), want)
	}
}

func TestConfigureShellStartupJailSafe(t *testing.T) {
	for _, key := range []string{"ZDOTDIR", "HISTFILE", "ZSH_COMPDUMP"} {
		t.Setenv(key, "original")
	}

	zdotdir, err := configureShellStartup(false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(zdotdir) })

	if zdotdir == "" {
		t.Fatal("jail-safe startup did not return a zdotdir")
	}
	if _, err := os.Stat(filepath.Join(zdotdir, ".zshrc")); err != nil {
		t.Fatalf("jail .zshrc missing: %v", err)
	}
	if os.Getenv("ZDOTDIR") != zdotdir {
		t.Errorf("ZDOTDIR = %q, want %q", os.Getenv("ZDOTDIR"), zdotdir)
	}
}

func TestConfigureShellStartupFullRC(t *testing.T) {
	for _, key := range []string{"ZDOTDIR", "HISTFILE", "ZSH_COMPDUMP"} {
		t.Setenv(key, "original")
	}

	zdotdir, err := configureShellStartup(true)
	if err != nil {
		t.Fatal(err)
	}
	if zdotdir != "" {
		t.Fatalf("full-rc returned zdotdir %q", zdotdir)
	}
	for _, key := range []string{"ZDOTDIR", "HISTFILE", "ZSH_COMPDUMP"} {
		if got := os.Getenv(key); got != "original" {
			t.Errorf("%s = %q, want original", key, got)
		}
	}
}

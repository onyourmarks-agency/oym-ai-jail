package jail

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/onyourmarks-agency/oym-ai-jail/internal/agents"
	"github.com/onyourmarks-agency/oym-ai-jail/internal/sandbox"
)

const jailZshrc = `export HISTFILE="$ZDOTDIR/.zsh_history"
export HISTSIZE=10000
export SAVEHIST=10000
setopt interactivecomments
autoload -Uz compinit
compinit -i -d "${ZSH_COMPDUMP:-$ZDOTDIR/.zcompdump}"
PROMPT='%F{214}[jail]%f %n@%m %1~ %# '
`

func newShellCmd() *cobra.Command {
	var fullRC bool

	cmd := &cobra.Command{
		Use:   "shell",
		Short: "Open an interactive zsh inside the jail.",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			rc, err := loadResolved()

			if err != nil {
				return err
			}

			cwd, err := os.Getwd()

			if err != nil {
				return err
			}

			project, workspace, inWorkspace, _ := rc.Project(cwd)

			zdotdir, err := configureShellStartup(fullRC)

			if err != nil {
				return err
			}

			if zdotdir != "" {
				defer os.RemoveAll(zdotdir)
			}

			if stdinIsTerminal() {
				switch {
				case inWorkspace:
					fmt.Printf("oym-ai-jail active | write: %s | workspace: %s\n", project, workspace)
				default:
					fmt.Printf("oym-ai-jail active | %s is outside your workspaces — invisible, tmp only\n", cwd)
				}
				if fullRC {
					fmt.Println("shell: using your full zsh startup — permission errors from protected rc paths are expected")
				} else {
					fmt.Println("shell: using jail-safe zsh startup (PATH inherited; use --full-rc for ~/.zshrc)")
				}
			}

			self, _ := selfPath()
			profile := sandbox.Build(rc, agents.Enabled(rc), cwd, self)

			return sandbox.Run(profile, []string{"/bin/zsh", "-l"})
		},
	}
	cmd.Flags().BoolVar(&fullRC, "full-rc", false, "source your normal zsh startup files (may show permission errors from protected paths)")
	return cmd
}

func configureShellStartup(fullRC bool) (string, error) {
	if fullRC {
		return "", nil
	}

	zdotdir, err := prepareJailZdotdir()

	if err != nil {
		return "", err
	}

	if err := applyJailShellEnv(zdotdir); err != nil {
		os.RemoveAll(zdotdir)
		return "", err
	}

	return zdotdir, nil
}

func prepareJailZdotdir() (string, error) {
	zdotdir, err := os.MkdirTemp("", "oym-ai-jail-zsh-")

	if err != nil {
		return "", fmt.Errorf("creating temporary zsh startup dir: %w", err)
	}

	if err := os.WriteFile(filepath.Join(zdotdir, ".zshrc"), []byte(jailZshrc), 0o600); err != nil {
		os.RemoveAll(zdotdir)
		return "", fmt.Errorf("writing jail zshrc: %w", err)
	}

	return zdotdir, nil
}

func applyJailShellEnv(zdotdir string) error {
	vars := []struct{ key, value string }{
		{"ZDOTDIR", zdotdir},
		{"HISTFILE", filepath.Join(zdotdir, ".zsh_history")},
		{"ZSH_COMPDUMP", filepath.Join(zdotdir, ".zcompdump")},
	}
	for _, v := range vars {
		if err := os.Setenv(v.key, v.value); err != nil {
			return fmt.Errorf("setting %s: %w", v.key, err)
		}
	}
	return nil
}

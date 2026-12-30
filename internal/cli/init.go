package cli

import (
	"fmt"
	"io"

	"wg/internal/app"
)

type InitCmd struct {
	Force bool `help:"Replace an existing regular setup hook."`
	Empty bool `help:"Install a hook that does nothing, for a repository that needs no setup."`
}

func (c *InitCmd) Run(rt *runtime) error {
	application := app.App{Cwd: rt.cwd, Environ: rt.environ, GitRunner: rt.gitRunner}
	result, err := application.Init(rt.ctx, app.InitOptions{Force: c.Force, Empty: c.Empty})
	if err != nil {
		return err
	}
	if c.Empty {
		_, err := fmt.Fprintf(rt.stdout, "Installed a setup hook that does nothing: %s\n", result.HookPath)
		return err
	}
	return renderInitResult(rt.stdout, result)
}

func renderInitResult(w io.Writer, result app.InitResult) error {
	_, err := fmt.Fprintf(w, `Initialized setup hook: %s

Tailor it before running wg new:
- Configure .worktreeinclude and use wg copy-ignored
- Create or update local environment files
- Install project dependencies
- Symlink resources shared with the primary worktree
- Enable environment tooling such as direnv
`, result.HookPath)
	return err
}

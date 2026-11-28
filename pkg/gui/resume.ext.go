package gui

import "github.com/jesseduffield/lazygit/pkg/resume"

// Tells the terminal to bring lazygit back in the repo it is now in, should
// the terminal restart.
func (gui *Gui) reportResumeCommand() {
	repoPaths := gui.git.RepoPaths

	// A resumed lazygit has only its directory to find the repo from, so a
	// repo that git needs the environment to find can't be resumed.
	if len(repoPaths.GitLocationEnvVars()) > 0 {
		gui.g.WriteToTerminal(resume.Clear())
		return
	}

	gui.g.WriteToTerminal(resume.Report(repoPaths.WorktreePath()))
}

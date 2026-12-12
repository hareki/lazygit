package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectViaCliArgInLinkedWorktree = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Select a file in the Files panel of a linked worktree on startup using the --file CLI arg",
	ExtraCmdArgs: []string{"--file=dir/file-two"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file-one", "original content\n")
		shell.CreateFileAndAdd("dir/file-two", "original content\n")
		shell.Commit("add files")
		shell.AddWorktree("HEAD", "../linked-worktree", "mybranch")
		shell.Chdir("../linked-worktree")
		shell.UpdateFile("file-one", "new content\n")
		shell.UpdateFile("dir/file-two", "new content\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("file-two"))
	},
})

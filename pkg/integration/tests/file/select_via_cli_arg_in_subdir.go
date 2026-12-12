package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectViaCliArgInSubdir = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The path of the --file CLI arg is relative to the directory that lazygit starts in, even if that isn't the root of the worktree",
	ExtraCmdArgs: []string{"--file=file-two"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFile("file-one", "original content\n")
		shell.CreateDir("dir")
		shell.CreateFile("dir/file-two", "original content\n")
		shell.Chdir("dir")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("file-two"))
	},
})

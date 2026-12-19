package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var NvimIconInNvimTerminal = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Open the bottom line with an nvim icon while running in a terminal of nvim",
	ExtraCmdArgs: []string{},
	ExtraEnvVars: map[string]string{"NVIM": "/tmp/nvim.sock"},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.NerdFontsVersion = "3"
	},
	SetupRepo: func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().Focus()
		t.Views().NvimIndicator().IsVisible().Content(Equals("\uf36f  "))
		t.Views().Options().Content(
			Equals("Commit: c | Stash: s | Reset: D | Keybindings: ?"))
	},
})

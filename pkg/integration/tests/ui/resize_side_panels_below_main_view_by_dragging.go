package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ResizeSidePanelsBelowMainViewByDragging = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Resize the side panels by dragging the boundary between them and the main view in portrait mode, where the side panels are below the main view",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        80,
	Height:       40,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.PortraitMode = "always"
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CreateFile("file", "content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Main().
			HasHeight(16)

		// The top edge of the status panel is part of the boundary
		t.Views().Status().
			Hover(10, -1)

		t.Views().Options().
			Content(Equals("Drag to resize | Double-click to reset"))

		t.Views().Status().
			ClickAndHold(10, -1).
			MouseMove(10, 3).
			MouseRelease()

		t.Views().Main().
			HasHeight(20)
		t.Views().Files().
			IsFocused()

		t.Views().Status().
			DoubleClick(10, -1)

		t.Views().Main().
			HasHeight(16)
	},
})

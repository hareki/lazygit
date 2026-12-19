package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// A screen six rows high, whose last row is the bottom line
func bottomLineArgs(nvimIndicator string) WindowArrangementArgs {
	return WindowArrangementArgs{
		Width:                  75,
		Height:                 6,
		UserConfig:             config.GetDefaultConfig(),
		CurrentWindow:          "files",
		CurrentSideWindow:      "files",
		ActiveViewForWindow:    func(window string) string { return window },
		ContentHeightForWindow: func(string) int { return 0 },
		MainPanes:              types.MainPaneOnly,
		ScreenMode:             types.SCREEN_NORMAL,
		InformationStr:         "information",
		NvimIndicator:          nvimIndicator,
	}
}

func TestNvimIndicatorOpensTheBottomLine(t *testing.T) {
	scenarios := []struct {
		name       string
		mutateArgs func(*WindowArrangementArgs)
		nextWindow string
	}{
		{
			name:       "options",
			mutateArgs: func(args *WindowArrangementArgs) {},
			nextWindow: "options",
		},
		{
			name:       "app status",
			mutateArgs: func(args *WindowArrangementArgs) { args.AppStatus = "Fetching /" },
			nextWindow: "appStatus",
		},
		{
			name: "search prompt",
			mutateArgs: func(args *WindowArrangementArgs) {
				args.InSearchPrompt = true
				args.SearchPrefix = "Search: "
			},
			nextWindow: "searchPrefix",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			args := bottomLineArgs("\uf36f  ")
			s.mutateArgs(&args)

			dimensions := GetWindowDimensions(args)

			indicator := dimensions["nvimIndicator"]
			assert.Equal(t, [3]int{0, 2, 5}, [3]int{indicator.X0, indicator.X1, indicator.Y0})
			assert.Equal(t, 3, dimensions[s.nextWindow].X0)
		})
	}
}

func TestNoNvimIndicatorOutsideNvim(t *testing.T) {
	args := bottomLineArgs("")
	args.AppStatus = "Fetching /"

	dimensions := GetWindowDimensions(args)

	assert.NotContains(t, dimensions, "nvimIndicator")
	assert.Equal(t, 0, dimensions["appStatus"].X0)
}

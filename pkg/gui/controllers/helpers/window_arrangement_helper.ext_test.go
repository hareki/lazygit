package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBottomLineStandsOffTheLeftEdge(t *testing.T) {
	scenarios := []struct {
		name        string
		mutateArgs  func(*WindowArrangementArgs)
		firstWindow string
	}{
		{
			name:        "options",
			mutateArgs:  func(args *WindowArrangementArgs) {},
			firstWindow: "options",
		},
		{
			name:        "app status",
			mutateArgs:  func(args *WindowArrangementArgs) { args.AppStatus = "Fetching /" },
			firstWindow: "appStatus",
		},
		{
			name: "app status filling the bottom line",
			mutateArgs: func(args *WindowArrangementArgs) {
				args.UserConfig.Gui.ShowBottomLine = false
				args.AppStatus = "Fetching /"
			},
			firstWindow: "appStatus",
		},
		{
			name: "search prompt",
			mutateArgs: func(args *WindowArrangementArgs) {
				args.InSearchPrompt = true
				args.SearchPrefix = "Search: "
			},
			firstWindow: "searchPrefix",
		},
		{
			name:        "nvim indicator",
			mutateArgs:  func(args *WindowArrangementArgs) { args.NvimIndicator = "\uf36f  " },
			firstWindow: "nvimIndicator",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			args := bottomLineArgs("")
			s.mutateArgs(&args)

			dimensions := GetWindowDimensions(args)

			first := dimensions[s.firstWindow]
			assert.Equal(t, [2]int{1, 5}, [2]int{first.X0, first.Y0})
		})
	}
}

func TestBottomLineStandsOffTheRightEdge(t *testing.T) {
	scenarios := []struct {
		name       string
		mutateArgs func(*WindowArrangementArgs)
		lastWindow string
	}{
		{
			name:       "information",
			mutateArgs: func(args *WindowArrangementArgs) {},
			lastWindow: "information",
		},
		{
			name: "information alone",
			mutateArgs: func(args *WindowArrangementArgs) {
				args.UserConfig.Gui.ShowBottomLine = false
				args.IsAnyModeActive = true
			},
			lastWindow: "information",
		},
		{
			name: "app status filling the bottom line",
			mutateArgs: func(args *WindowArrangementArgs) {
				args.UserConfig.Gui.ShowBottomLine = false
				args.AppStatus = "Fetching /"
			},
			lastWindow: "appStatus",
		},
		{
			name: "search prompt",
			mutateArgs: func(args *WindowArrangementArgs) {
				args.InSearchPrompt = true
				args.SearchPrefix = "Search: "
			},
			lastWindow: "search",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			args := bottomLineArgs("")
			s.mutateArgs(&args)

			dimensions := GetWindowDimensions(args)

			last := dimensions[s.lastWindow]
			assert.Equal(t, [2]int{args.Width - 2, 5}, [2]int{last.X1, last.Y0})
		})
	}
}

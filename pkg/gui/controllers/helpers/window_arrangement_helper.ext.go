package helpers

import (
	"slices"

	"github.com/jesseduffield/lazycore/pkg/boxlayout"
)

// This fork shows the side panels right of the main view, or below it when the
// two are stacked vertically, rather than left of it or above it.
const sidePanelsLast = true

// midSectionChildren returns the side section and the main section in the order
// in which they are shown.
func midSectionChildren(sideSection, mainSection *boxlayout.Box) []*boxlayout.Box {
	if sidePanelsLast {
		return []*boxlayout.Box{mainSection, sideSection}
	}
	return []*boxlayout.Box{sideSection, mainSection}
}

// withMargins keeps a blank cell between either edge of the screen and the
// bottom line: left of whatever opens it (the nvim indicator, the app status,
// the options, or the search prompt), and right of whatever closes it (the
// information, for one).
func withMargins(children []*boxlayout.Box) []*boxlayout.Box {
	if len(children) == 0 {
		return children
	}

	return slices.Concat([]*boxlayout.Box{{Size: 1}}, children, []*boxlayout.Box{{Size: 1}})
}

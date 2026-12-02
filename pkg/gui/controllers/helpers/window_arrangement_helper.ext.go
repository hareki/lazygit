package helpers

import "github.com/jesseduffield/lazycore/pkg/boxlayout"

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

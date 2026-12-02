package helpers

// fromSidePanelsEdge converts the range [across0, across1] of coordinates across
// the boundary into coordinates counted from the edge of the screen that the
// side panels are at. Counted from there, the side panels come first no matter
// which side of the main view they are on, so a side section that ends at pos is
// pos+1 wide.
func (self SidePanelArrangement) fromSidePanelsEdge(across0, across1 int) (int, int) {
	if !self.SidePanelsLast {
		return across0, across1
	}
	return self.ScreenSize - 1 - across1, self.ScreenSize - 1 - across0
}

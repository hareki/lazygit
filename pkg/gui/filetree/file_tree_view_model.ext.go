package filetree

// Try to select the given path if present, expanding any collapsed parent
// directories along the way so the file is reachable. filepath must be a
// repo-root-relative path using forward slashes. If the path is in several
// sections, the first one that is shown wins. Does nothing and returns false if
// the path isn't in the tree.
func (self *FileTreeViewModel) SelectPath(filepath string, showRootItem bool) bool {
	internalPath := InternalTreePathForFilePath(filepath, showRootItem)
	for _, section := range self.Sections() {
		self.ExpandToPath(internalPath, section.Section)
		if index, found := self.GetIndexForPath(internalPath, section.Section); found {
			self.SetSelection(index)
			return true
		}
	}
	return false
}

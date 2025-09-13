package filetree

func (self *SectionedFileTree) IsCollapsed(path string, section FileTreeSection) bool {
	return self.treeForSection(section).IsCollapsed(path)
}

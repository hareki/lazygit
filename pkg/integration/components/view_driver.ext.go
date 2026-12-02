package components

import "fmt"

// asserts on the height of the view, including its frame
func (self *ViewDriver) HasHeight(expected int) *ViewDriver {
	self.t.assertWithRetries(func() (bool, string) {
		var actual int
		self.readOnUIThread(func() {
			actual = self.getView().Height()
		})
		return actual == expected, fmt.Sprintf("%s: Expected height %d, got %d", self.context, expected, actual)
	})

	return self
}

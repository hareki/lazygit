package helpers

import (
	"os"

	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
)

// NvimIndicator is what opens the bottom line while lazygit runs in a terminal
// of nvim, which hands its jobs the address of its server in $NVIM. It is empty
// elsewhere, and without icons.
func NvimIndicator() string {
	if !icons.IsIconEnabled() || os.Getenv("NVIM") == "" {
		return ""
	}
	// Two blank cells: a terminal may draw the icon over the first one
	return icons.NVIM_ICON.Icon + "  "
}

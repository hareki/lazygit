package icons

import (
	"log"

	"github.com/samber/lo"
)

type IconProperties struct {
	Icon  string
	Color string
}

// Opens the options bar while lazygit runs in a terminal of nvim
var NVIM_ICON = IconProperties{Icon: "\uf36f", Color: ctpSky} // 

var isIconEnabled = false

func IsIconEnabled() bool {
	return isIconEnabled
}

func SetNerdFontsVersion(version string) {
	if version == "" {
		isIconEnabled = false
	} else {
		if !lo.Contains([]string{"2", "3"}, version) {
			log.Fatalf("Unsupported nerdFontVersion %s", version)
		}

		if version == "2" {
			patchGitIconsForNerdFontsV2()
			patchFileIconsForNerdFontsV2()
			NVIM_ICON.Icon = "\ue7c5" // 
		}

		isIconEnabled = true
	}
}

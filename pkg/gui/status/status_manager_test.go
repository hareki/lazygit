package status

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/stretchr/testify/assert"
)

func TestStatusStringShowsNewestToast(t *testing.T) {
	statusManager := NewStatusManager()
	statusManager.AddToastStatus("first toast", types.ToastKindStatus)
	statusManager.AddToastStatus("second toast", types.ToastKindStatus)

	message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
	assert.Equal(t, "second toast", message)
}

func TestStatusStringShowsToastAboveLaterWaitingStatus(t *testing.T) {
	statusManager := NewStatusManager()
	statusManager.AddToastStatus("toast", types.ToastKindError)

	_ = statusManager.WithWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
		assert.Equal(t, "toast", message)
		return nil
	})
}

func TestStatusStringShowsToastAboveEarlierWaitingStatus(t *testing.T) {
	statusManager := NewStatusManager()

	_ = statusManager.WithWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		statusManager.AddToastStatus("toast", types.ToastKindError)

		message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
		assert.Equal(t, "toast", message)
		return nil
	})
}

func TestStatusStringShowsNewestWaitingStatusWithoutToasts(t *testing.T) {
	statusManager := NewStatusManager()

	_ = statusManager.WithWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		return statusManager.WithWaitingStatus("Rebasing", func() {}, func(*WaitingStatusHandle) error {
			message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
			assert.Regexp(t, "^Rebasing ", message)
			return nil
		})
	})
}

func TestStatusStringShowsWaitingStatusAboveLaterLowPriorityOne(t *testing.T) {
	statusManager := NewStatusManager()

	_ = statusManager.WithWaitingStatus("Rebasing", func() {}, func(*WaitingStatusHandle) error {
		return statusManager.WithLowPriorityWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
			message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
			assert.Regexp(t, "^Rebasing ", message)
			return nil
		})
	})
}

func TestStatusStringShowsLowPriorityWaitingStatusIfThereIsNoOther(t *testing.T) {
	statusManager := NewStatusManager()

	_ = statusManager.WithLowPriorityWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
		assert.Regexp(t, "^Fetching ", message)
		return nil
	})
}

func TestStatusStringShowsToastAboveLowPriorityWaitingStatus(t *testing.T) {
	statusManager := NewStatusManager()

	_ = statusManager.WithLowPriorityWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		statusManager.AddToastStatus("toast", types.ToastKindError)

		message, _ := statusManager.GetStatusString(config.GetDefaultConfig())
		assert.Equal(t, "toast", message)
		return nil
	})
}

func TestWaitingStatusTakesItsThemeColor(t *testing.T) {
	userConfig := config.GetDefaultConfig()
	userConfig.Gui.Theme.WaitingStatusColor = []string{"#f9e2af"}
	theme.UpdateTheme(userConfig.Gui.Theme)
	t.Cleanup(func() { theme.UpdateTheme(config.GetDefaultConfig().Gui.Theme) })
	yellow := gocui.NewRGBColor(0xf9, 0xe2, 0xaf)

	statusManager := NewStatusManager()
	_ = statusManager.WithWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		_, color := statusManager.GetStatusString(userConfig)
		assert.Equal(t, yellow, color)

		statusManager.AddToastStatus("toast", types.ToastKindStatus)
		_, color = statusManager.GetStatusString(userConfig)
		assert.Equal(t, gocui.ColorCyan, color)

		statusManager.AddToastStatus("error", types.ToastKindError)
		_, color = statusManager.GetStatusString(userConfig)
		assert.Equal(t, gocui.ColorRed, color)
		return nil
	})
}

func TestWaitingStatusEndsInABlankCellAfterItsSpinner(t *testing.T) {
	userConfig := config.GetDefaultConfig()
	userConfig.Gui.Spinner.Frames = []string{"x"}

	statusManager := NewStatusManager()
	_ = statusManager.WithWaitingStatus("Fetching", func() {}, func(*WaitingStatusHandle) error {
		message, _ := statusManager.GetStatusString(userConfig)
		assert.Equal(t, "Fetching x ", message)
		return nil
	})
}

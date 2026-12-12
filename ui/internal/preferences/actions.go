package preferences

import (
	"easysend/ui/internal/view"

	"github.com/xmhrnx/giode/v2/services/support"
)

// Actions connects the settings controls to the application shell.
type Actions struct {
	*view.Context
	Help              *support.Support
	ApplyTheme        func()
	SetLanguage       func(string)
	OpenPrivacyPolicy func()
	NetworkLog        func() string
	CanReport         bool
	DonateText        string
}

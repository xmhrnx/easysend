package view

import (
	"easysend/internal/engine"
	"easysend/internal/settings"

	"github.com/xmhrnx/giode/v2"
)

// Context provides application services shared by the screens.
type Context struct {
	App            *giode.App
	Engine         *engine.Engine
	Toast          func(giode.ToastKind, string)
	Copy           func(string, string)
	UpdateSettings func(func(*settings.Settings))
}

package send

import (
	"easysend/ui/internal/design"
	"easysend/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// dropAction is one way to add something to send.
type dropAction struct {
	label, icon string
	button      *giode.ButtonElement    // wide windows
	tile        *giode.PressableElement // phones
}

// dropZone invites the user to drop or pick what to send.
type dropZone struct {
	u       *Selection
	actions []*dropAction
}

func newDropZone(u *Selection) *dropZone {
	d := &dropZone{u: u}
	add := func(label, iconName string, primary bool, fn func()) {
		a := &dropAction{label: label, icon: iconName}
		if primary {
			a.button = design.PrimaryButton(label, iconName, fn)
		} else {
			a.button = design.SoftButton(label, iconName, fn)
		}
		a.tile = giode.Pressable(func(ps giode.PressState) giode.Element { return actionTile(a, primary, ps) }, giode.Styles{FlexGrow: 1}).
			Label(label).OnClick(func(giode.ClickEvent) { fn() })
		d.actions = append(d.actions, a)
	}
	if !platform.IsDesktop {
		// On phones most of what people send lives in the photo library.
		add(design.Tr("Photos"), "image", true, u.pickMedia)
		add(design.Tr("Files"), "file", false, u.PickFiles)
	} else {
		add(design.Tr("Files"), "file", true, u.PickFiles)
	}
	if platform.IsDesktop {
		add(design.Tr("Folder"), "folder", false, u.pickFolder)
	}
	add(design.Tr("Text"), "text", false, func() { u.Compose() })
	add(design.Tr("Paste"), "clipboard", false, u.PasteText)
	return d
}

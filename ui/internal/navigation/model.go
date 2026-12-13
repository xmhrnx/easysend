package navigation

import (
	"easysend/internal/engine"
	"image"
)

type Model struct {
	Engine   *engine.Engine
	Logo     image.Image
	Current  Screen
	TopInset func() int
}

func (u *Model) Go(s Screen) { u.Current = s }

// Screen identifies a page of the app.
type Screen int

const (
	Send Screen = iota
	Receive
	Sync
	Activity
	Settings
)

// Entry describes one destination in the navigation.
type Entry struct {
	Screen Screen
	Label  string
	Icon   string
}

var Entries = []Entry{
	{Send, "Send", "send"},
	{Receive, "Receive", "inbox"},
	{Sync, "Sync", "sync"},
	{Activity, "Activity", "history"},
	{Settings, "Settings", "settings"},
}

// Badge returns the count shown next to a destination.
func (u *Model) Badge(s Screen) int {
	switch s {
	case Receive:
		return len(u.Engine.Requests())
	case Activity:
		n := 0
		for _, t := range u.Engine.Transfers.List() {
			if !t.Status.Finished() {
				n++
			}
		}
		return n
	case Send, Sync, Settings:
	}
	return 0
}

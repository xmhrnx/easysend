package design

import (
	"easysend/internal/item"
	"easysend/internal/localsend"
	"easysend/internal/transfer"
	"path"
	"strings"
	"time"
)

// DeviceIcon names the icon for a LocalSend device type.
func DeviceIcon(deviceType string) string {
	switch deviceType {
	case localsend.TypeMobile:
		return "phone"
	case localsend.TypeWeb:
		return "globe"
	case localsend.TypeServer, localsend.TypeHeadless:
		return "server"
	}
	return "laptop"
}

// FileIcon names the icon for a file name.
func FileIcon(name string) string {
	mime := item.MIMEOf(name)
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image"
	case strings.HasPrefix(mime, "video/"):
		return "video"
	case strings.HasPrefix(mime, "audio/"):
		return "music"
	case strings.HasPrefix(mime, "text/"):
		return "text"
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".xz":
		return "archive"
	}
	return "file"
}

func MethodLabel(m transfer.Method) string {
	switch m {
	case transfer.Internet:
		return Tr("Internet")
	case transfer.Browser:
		return Tr("Browser")
	case transfer.Nearby:
	}
	return Tr("Nearby")
}

// TimeAgo formats a past time ("just now", "5 min ago", "Mar 3").
func TimeAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return Tr("just now")
	case d < time.Hour:
		return Count("minutes_ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return Count("hours_ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return WeekdayTime(t)
	}
	return MonthDay(t)
}

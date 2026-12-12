package design

import (
	"easysend/internal/transfer"
	"strconv"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// Tr translates a message. The English text is the key, so a string the
// locale files lack shows in English; {name} placeholders are filled from
// the name, value pairs that follow.
func Tr(key string, kv ...any) string { return giode.Intl(key, kv...) }

// Count translates a message with plural forms, chosen by n.
func Count(key string, n int) string { return giode.Intl(key, "count", n) }

// Clock formats a time of day.
func Clock(t time.Time) string { return t.Format("15:04") }

// MonthDay is a date without a year ("Jan 2"), with the month named in
// the current language.
func MonthDay(t time.Time) string {
	return Tr("{month} {day}", "month", Tr("month."+strconv.Itoa(int(t.Month()))), "day", t.Day())
}

// WeekdayTime is a day of this week and a time ("Mon 15:04").
func WeekdayTime(t time.Time) string {
	return Tr("{weekday} {time}", "weekday", Tr("weekday."+strconv.Itoa(int(t.Weekday()))), "time", Clock(t))
}

// DateTime is a date and a time ("Jan 2 15:04").
func DateTime(t time.Time) string {
	return Tr("{date} {time}", "date", MonthDay(t), "time", Clock(t))
}

// Scope names a cache of Keyed components for the current language, so
// their labels are rebuilt when the language changes.
func Scope(name string) string { return name + "/" + i18n.Locale() }

// TitleOf describes a transfer in a few words, in the current language.
func TitleOf(t transfer.Transfer) string { return t.Title() }

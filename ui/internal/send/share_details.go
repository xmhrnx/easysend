package send

import (
	"easysend/internal/item"
	"easysend/ui/internal/design"
)

func (c *shareCard) details() string {
	v := c.v
	s := design.Count("items", len(v.Items)) + " · " + item.HumanSize(v.Size())
	if v.MaxDownloads > 0 {
		s += " · " + design.Tr("{done}/{max} downloads", "done", v.Downloads, "max", v.MaxDownloads)
	} else {
		if v.Downloads == 0 {
			s += " · " + design.Tr("not downloaded yet")
		} else {
			s += " · " + design.Count("downloaded_times", v.Downloads)
		}
	}
	if !v.Expires.IsZero() {
		s += " · " + design.Tr("stops {when}", "when", design.DateTime(v.Expires))
	}
	return s
}

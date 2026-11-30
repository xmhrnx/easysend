package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"easysend/internal/item"
)

// selectionPanel lists what will be sent.
type selectionPanel struct {
	u        *UI
	clear    *giode.ButtonElement
	newGroup *giode.ButtonElement
}

const selectionShown = 6

func newSelectionPanel(u *UI) *selectionPanel {
	small := giode.Styles{Color: "theme.muted", Background: colSurface3, BorderRadius: 10, FontSize: 13, Padding: giode.SymmetricInset(12, 6)}
	return &selectionPanel{u: u,
		clear:    giode.Button("Clear", small).Variant(giode.VariantGhost).OnClick(u.clearItems),
		newGroup: giode.Button("New group", small).Variant(giode.VariantGhost).Icon(icon("plus", 15, "")).OnClick(u.newGroup),
	}
}

func (p *selectionPanel) Layout(gtx layout.Context) layout.Dimensions {
	items := p.u.items
	var rows []giode.Element
	if tabs := p.groupTabs(); tabs != nil {
		rows = append(rows, tabs)
	}
	title := sectionTitle(plural(len(items), "item", "items")+" · "+item.HumanSize(item.TotalSize(items)), p.newGroup, p.clear)
	if len(items) == 0 {
		// A new group, waiting for files.
		title = sectionTitle("Empty group", p.clear)
		rows = append(rows, title, giode.Text("Add the files for this group, then tap the device to send them to. Other groups wait their turn.", stMuted))
		return card(giode.Styles{Gap: 10}, rows...).Layout(gtx)
	}
	rows = append(rows, title)
	for i, it := range items {
		if i == selectionShown {
			rows = append(rows, giode.Text("+ "+plural(len(items)-selectionShown, "more item", "more items"), stMuted))
			break
		}
		rows = append(rows, p.row(it))
	}
	return card(giode.Styles{Gap: 10}, rows...).Layout(gtx)
}

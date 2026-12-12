package ui

import (
	"easysend/assets"
	"easysend/ui/internal/design"
	"fmt"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"github.com/xmhrnx/giode/v2"
)

// LoadFonts registers Inter (and the Go fonts as a fallback for glyphs
// Inter lacks).
func LoadFonts() error {
	faces := []struct {
		data   []byte
		family string
		weight font.Weight
	}{
		{assets.InterRegular, design.FontText, font.Normal},
		{assets.InterMedium, design.FontText, font.Medium},
		{assets.InterSemiBold, design.FontText, font.SemiBold},
		{assets.InterBold, design.FontText, font.Bold},
		{assets.InterDisplayBold, design.FontDisplay, font.Bold},
	}
	var all []font.FontFace
	for _, f := range faces {
		parsed, err := opentype.ParseCollection(f.data)
		if err != nil {
			return fmt.Errorf("font %s: %w", f.family, err)
		}
		for _, p := range parsed {
			p.Font.Typeface = font.Typeface(f.family)
			p.Font.Weight = f.weight
			all = append(all, p)
		}
	}
	scripts, err := scriptFaces()
	if err != nil {
		return err
	}
	all = append(all, scripts...)
	all = append(all, gofont.Collection()...)
	giode.RegisterFonts(all)
	return nil
}

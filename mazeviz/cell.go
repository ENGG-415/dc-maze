// Author: M. Kokko
// Updated 10-Dec-2026
package mazeviz

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"log"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Celltype int

const (
	C_none Celltype = iota
	C_goal
	C_start
)

type Cell struct {
	Cellnum                int
	X                      int // RELATIVE TO SCREEN (not maze, x/y sawpped in maze)
	Y                      int // RELATIVE TO SCREEN (not maze, x/y sawpped in maze)
	Xmin, Xmax, Ymin, Ymax float32
	CX                     float32
	CY                     float32
	Size                   int
	Color                  color.RGBA
	Value                  float32
	Text                   string
	Type                   Celltype
	Showtext               bool
}

//go:embed PublicSans-Bold.ttf
var publicSansBold []byte

var (
	labelfontsource *text.GoTextFaceSource
	labelfontface   *text.GoTextFace
	fontOnce        sync.Once
)

func (c *Cell) UpdateGeometry(p Mazeparams) {
	row := c.Cellnum % p.M
	col := int(math.Floor(float64(c.Cellnum) / float64(p.M)))
	c.Size = p.CSZ
	c.X = p.CSP + p.CSK*col
	c.Y = p.CSP + (p.M-row-1)*(p.CSK)
	c.CX = float32(c.X) + float32(c.Size)/2
	c.CY = float32(c.Y) + float32(c.Size)/2
	c.Xmin = float32(c.X)
	c.Xmax = c.Xmin + float32(c.Size)
	c.Ymin = float32(c.Y)
	c.Ymax = c.Ymin + float32(c.Size)
	celltextinit(float64(p.CSZ) / 2)
	if p.HasValues {
		c.Showtext = true
	} else {
		c.Showtext = false
	}
}

func celltextinit(fontsize float64) {
	fontOnce.Do(func() {
		s, err := text.NewGoTextFaceSource(bytes.NewReader(publicSansBold))
		if err != nil {
			log.Fatal(err)
		}
		labelfontsource = s
	})
	if labelfontface == nil || labelfontface.Size != fontsize {
		labelfontface = &text.GoTextFace{
			Source: labelfontsource,
			Size:   fontsize,
		}
	}
}

func (c *Cell) Draw(screen *ebiten.Image) {

	clr := color.RGBA{0x55, 0x55, 0x55, 0xff}
	if c.Type == C_goal {
		clr = color.RGBA{0x00, 0xa0, 0x00, 0xff}
	}
	vector.FillRect(screen, float32(c.X), float32(c.Y), float32(c.Size), float32(c.Size), clr, false)

	if c.Showtext {
		textstring := fmt.Sprintf("%0.0f", c.Value)
		w, h := text.Measure(textstring, labelfontface, labelfontface.Size)
		x := float64(c.X) + (float64(c.Size)-float64(w))/2
		y := float64(c.Y) + (float64(c.Size)-float64(h))/2

		op := &text.DrawOptions{}
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleWithColor(color.RGBA{0xb0, 0xb0, 0xb0, 0xff})
		op.LineSpacing = labelfontface.Size
		text.Draw(screen, textstring, labelfontface, op)
	}

}

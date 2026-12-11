// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Walltype int

const (
	W_none     Walltype = iota // no wall here
	W_latent                   // true wall here, but not yet observed
	W_observed                 // true wall here, and it has been observed
	W_phantom                  // not a true wall, but erroneously observed as a wall
)

type Wall struct {
	NodeA, NodeB           int
	X0, Y0, X1, Y1         float32 // line endpoints
	Xmin, Xmax, Ymin, Ymax float32
	Width                  float32
	Type                   Walltype
}

// Terminology:
// (x,y) coordinates relative to maze vs. (X,Y) coordinates relative to screen
// NodeA: upper node of vertical lines, left node of horizontal lines
// NodeB: lower node of vertical lines, right node of horizontal lines
func (w *Wall) UpdateGeometry(p Mazeparams) {

	nax := w.NodeA % (p.M + 1)
	nay := int(math.Floor(float64(w.NodeA) / float64(p.M+1)))
	nbx := w.NodeB % (p.M + 1)
	nby := int(math.Floor(float64(w.NodeB) / float64(p.M+1)))

	w.X0 = float32(p.CSP)/2 + float32(nay*p.CSK)
	w.Y0 = float32(p.CSP)/2 + float32((p.M-nax)*p.CSK)

	w.X1 = float32(p.CSP)/2 + float32(nby*p.CSK)
	w.Y1 = float32(p.CSP)/2 + float32((p.M-nbx)*p.CSK)

	w.Xmin = w.X0 - float32(p.CSP)/2
	w.Xmax = w.X1 + float32(p.CSP)/2
	w.Ymin = w.Y0 - float32(p.CSP)/2
	w.Ymax = w.Y1 + float32(p.CSP)/2
	w.Width = float32(p.CSP)

}

func (l *Wall) Draw(screen *ebiten.Image) {
	var path vector.Path
	path.MoveTo(l.X0, l.Y0)
	path.LineTo(l.X1, l.Y1)

	var clr color.RGBA
	switch l.Type {
	case W_observed:
		clr = color.RGBA{0xd9, 0x00, 0x00, 0xff}
	case W_latent:
		clr = color.RGBA{0xd9, 0x80, 0x80, 0xff}
	case W_none:
		clr = color.RGBA{0x80, 0x80, 0x80, 0xff}
	case W_phantom:
		clr = color.RGBA{0x80, 0xd9, 0xd9, 0xff}
	}

	dop := &vector.DrawPathOptions{}
	dop.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(screen, &path, &vector.StrokeOptions{
		Width:    l.Width,
		LineCap:  vector.LineCapRound,
		LineJoin: vector.LineJoinRound,
	}, dop)

}

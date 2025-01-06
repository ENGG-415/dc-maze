// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"image/color"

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
	X0, Y0, X1, Y1         float32 // line endpoints
	Xmin, Xmax, Ymin, Ymax float32
	Width                  float32
	Type                   Walltype
}

func (l *Wall) Draw(screen *ebiten.Image) {

	whiteImage.Fill(color.White)

	var path vector.Path
	path.MoveTo(l.X0, l.Y0)
	path.LineTo(l.X1, l.Y1)

	op := &vector.StrokeOptions{}
	op.LineCap = vector.LineCapRound
	op.LineJoin = vector.LineJoinRound
	op.Width = l.Width
	vs, is := path.AppendVerticesAndIndicesForStroke([]ebiten.Vertex{}, []uint16{}, op)

	for i := range vs {
		vs[i].SrcX = 1
		vs[i].SrcY = 1
		switch l.Type {
		case W_observed:
			vs[i].ColorR = 0.85
			vs[i].ColorG = 0
			vs[i].ColorB = 0
		case W_latent:
			vs[i].ColorR = 0.85
			vs[i].ColorG = 0.5
			vs[i].ColorB = 0.5
		case W_none:
			vs[i].ColorR = 0.5
			vs[i].ColorG = 0.5
			vs[i].ColorB = 0.5
		case W_phantom:
			vs[i].ColorR = 0.5
			vs[i].ColorG = 0.85
			vs[i].ColorB = 0.85
		}
		vs[i].ColorA = 1
	}
	screen.DrawTriangles(vs, is, whiteSubImage, &ebiten.DrawTrianglesOptions{
		AntiAlias: false,
	})

}

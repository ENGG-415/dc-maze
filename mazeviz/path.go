package mazeviz

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Path struct {
	Cellnums []int
	X        []float32
	Y        []float32
	Color    color.RGBA
	Width    float32
}

func (p *Path) Draw(screen *ebiten.Image) {
	if len(p.X) == 0 {
		return
	}

	var path vector.Path
	path.MoveTo(p.X[0], p.Y[0])
	for i := 1; i < len(p.X); i++ {
		path.LineTo(p.X[i], p.Y[i])
	}

	dop := &vector.DrawPathOptions{}
	dop.ColorScale.ScaleWithColor(color.RGBA{p.Color.R, p.Color.G, p.Color.B, 0xff})
	dop.ColorScale.ScaleAlpha(0.75)

	vector.StrokePath(screen, &path, &vector.StrokeOptions{
		Width:    p.Width,
		LineCap:  vector.LineCapRound,
		LineJoin: vector.LineJoinRound,
	}, dop)
}

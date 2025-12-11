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
	whiteImage.Fill(color.White)

	var path vector.Path
	path.MoveTo(p.X[0], p.Y[0])
	for i := 1; i < len(p.X); i++ {
		path.LineTo(p.X[i], p.Y[i])
	}

	op := &vector.StrokeOptions{}
	op.LineCap = vector.LineCapRound
	op.LineJoin = vector.LineJoinRound
	op.Width = p.Width
	vs, is := path.AppendVerticesAndIndicesForStroke([]ebiten.Vertex{}, []uint16{}, op)

	for i := range vs {
		vs[i].SrcX = 1
		vs[i].SrcY = 1
		vs[i].ColorR = float32(p.Color.R) / 255.0
		vs[i].ColorG = float32(p.Color.G) / 255.0
		vs[i].ColorB = float32(p.Color.B) / 255.0
		vs[i].ColorA = float32(p.Color.A) / 255.0
	}
	screen.DrawTriangles(vs, is, whiteSubImage, &ebiten.DrawTrianglesOptions{
		AntiAlias: false,
	})
}

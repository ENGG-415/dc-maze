// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Agent struct {
	Cellnum   int
	CellX     float32
	CellY     float32
	CellSize  float32
	LineWidth float32
	ThetaDeg  int // [degrees] // TODO: integer degrees is weird, used to avoid precision issues in comparison. maybe only allow four rotation states
	Color     color.RGBA
	Visible   bool
}

func (a *Agent) UpdateGeometry(p Mazeparams) {
	a.CellSize = float32(p.CSZ)
	row := a.Cellnum % p.M
	col := int(math.Floor(float64(a.Cellnum) / float64(p.M)))
	a.CellX = float32(p.CSP+p.CSK*col) + float32(p.CSZ)/2
	a.CellY = float32(p.CSP+(p.M-row-1)*(p.CSK)) + float32(p.CSZ)/2
	// print agent position for debugging
	log.Printf("Agent at cell %d: (X,Y)=(%.1f,%.1f)\n", a.Cellnum, a.CellX, a.CellY)
}

func (a *Agent) Draw(screen *ebiten.Image) {
	if !a.Visible {
		return
	}
	whiteImage.Fill(color.White)

	var path vector.Path
	theta := float64(a.ThetaDeg) * math.Pi / 180.0
	path.MoveTo(a.CellX+0.4*a.CellSize*float32(math.Sin(theta)), a.CellY-0.4*a.CellSize*float32(math.Cos(theta)))
	path.LineTo(a.CellX+0.25*a.CellSize*float32(math.Cos(theta))-0.4*a.CellSize*float32(math.Sin(theta)), a.CellY+0.25*a.CellSize*float32(math.Sin(theta))+0.4*a.CellSize*float32(math.Cos(theta)))
	path.LineTo(a.CellX-0.25*a.CellSize*float32(math.Cos(theta))-0.4*a.CellSize*float32(math.Sin(theta)), a.CellY-0.25*a.CellSize*float32(math.Sin(theta))+0.4*a.CellSize*float32(math.Cos(theta)))
	path.Close()

	/*op := &vector.StrokeOptions{}
	op.LineCap = vector.LineCapRound
	op.LineJoin = vector.LineJoinRound
	op.Width = a.LineWidth*/
	vs, is := path.AppendVerticesAndIndicesForFilling([]ebiten.Vertex{}, []uint16{})

	for i := range vs {
		vs[i].SrcX = 1
		vs[i].SrcY = 1
		vs[i].ColorR = float32(a.Color.R) / 255
		vs[i].ColorG = float32(a.Color.G) / 255
		vs[i].ColorB = float32(a.Color.B) / 255
		vs[i].ColorA = 0.5
	}
	screen.DrawTriangles(vs, is, whiteSubImage, &ebiten.DrawTrianglesOptions{
		AntiAlias: false,
		FillRule:  ebiten.FillRuleNonZero,
	})
}

// Author: M. Kokko
// Updated 10-Dec-2026
package mazeviz

import (
	"image/color"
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
}

func (a *Agent) Draw(screen *ebiten.Image) {
	if !a.Visible {
		return
	}

	var path vector.Path
	theta := float64(a.ThetaDeg) * math.Pi / 180.0
	path.MoveTo(a.CellX+0.4*a.CellSize*float32(math.Sin(theta)), a.CellY-0.4*a.CellSize*float32(math.Cos(theta)))
	path.LineTo(a.CellX+0.25*a.CellSize*float32(math.Cos(theta))-0.4*a.CellSize*float32(math.Sin(theta)), a.CellY+0.25*a.CellSize*float32(math.Sin(theta))+0.4*a.CellSize*float32(math.Cos(theta)))
	path.LineTo(a.CellX-0.25*a.CellSize*float32(math.Cos(theta))-0.4*a.CellSize*float32(math.Sin(theta)), a.CellY-0.25*a.CellSize*float32(math.Sin(theta))+0.4*a.CellSize*float32(math.Cos(theta)))
	path.Close()

	// original used a fixed alpha of 0.5 and ignored Color.A; preserved here
	dop := &vector.DrawPathOptions{}
	dop.ColorScale.ScaleWithColor(color.RGBA{a.Color.R, a.Color.G, a.Color.B, 0xff})
	dop.ColorScale.ScaleAlpha(0.75)

	vector.FillPath(screen, &path, &vector.FillOptions{
		FillRule: vector.FillRuleNonZero,
	}, dop)
}

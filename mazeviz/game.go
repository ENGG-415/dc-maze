// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/ENGG-415/dc-maze/mazeio"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (p *Mazeparams) Setparams(m, n, windowsize int) {
	p.M = m // # of rows
	p.N = n // # of columns
	numcells := max(m, n)
	p.CSZ = int(math.Round(float64(windowsize) / (1.1*float64(numcells) + 0.1))) //708
	p.CSP = int(math.Floor(((float64(windowsize) - float64(numcells*p.CSZ)) / float64(numcells+1))))
	p.CSK = p.CSZ + p.CSP
	p.WW = p.CSP + n*p.CSK // used in window size BUT! window size can't be an odd number of pixels (why??) -> bumps odd number down by one
	p.WH = p.CSP + m*p.CSK // used in window size BUT! window size can't be an odd number of pixels (why??) -> bumps odd number down by one
}

type Game struct {
	maze *Maze
	mode Mazemode
}

// aspect returns the maze width/height ratio implied by the cell/padding model
// used in Setparams (cell size 1, padding 0.1). Independent of pixel rounding.
func (p *Mazeparams) aspect() float64 {
	return (1.1*float64(p.N) + 0.1) / (1.1*float64(p.M) + 0.1)
}

// fitSize returns the largest aspect-correct (w, h) that fits inside (w, h).
func (p *Mazeparams) fitSize(w, h int) (int, int) {
	if w <= 0 || h <= 0 {
		return max(w, 1), max(h, 1)
	}
	a := p.aspect()
	fw, fh := float64(w), float64(h)
	if fw/fh > a {
		fw = fh * a
	} else {
		fh = fw / a
	}
	return int(math.Round(fw)), int(math.Round(fh))
}

type Mazemode int

const (
	M_mazegen Mazemode = iota
	M_mazesim
)

// GetDefaultWindowSize returns the initial window size as 75% of monitor height
func GetDefaultWindowSize() int {
	m := ebiten.Monitor()
	_, mh := m.Size()
	return (mh * 3) / 4 // 75% of monitor height
}

func (g *Game) Loadmaze(jsonfilename string, keepstate bool) (ww int, wh int, err error) {

	// default values
	ww = 0
	wh = 0
	err = nil

	// get default window size
	windowsize := GetDefaultWindowSize()

	// load a maze configuration from json
	readmaze, err := mazeio.Readjsonmaze(jsonfilename)
	if err != nil {
		return
	}

	// set parameters
	p := new(Mazeparams)
	p.Setparams(int(readmaze.M), int(readmaze.N), windowsize)
	ww = p.WW
	wh = p.WH

	// generate maze object
	mz, err := NewMaze(g.mode, *p)
	if err != nil {
		return
	}

	// add data from json maze element
	for _, e := range readmaze.Elements {
		switch e.Type {
		case mazeio.WALL: // wall types
			for i, v := range e.Data {
				var wt Walltype
				switch v {
				case 0:
					wt = W_none
				case 1:
					wt = W_latent
				case 2:
					wt = W_observed
				case 3:
					wt = W_phantom
				}
				// ALL true walls should be latent for simulator mode
				// when we initialize maze
				if !keepstate && mz.mode == M_mazesim && wt != W_none {
					wt = W_latent
				}
				mz.walls[i].Type = wt
			}
		case mazeio.CELL_TYPE: // cell types
			for i, v := range e.Data {
				var ct Celltype
				switch v {
				case 0:
					ct = C_none
				case 1:
					ct = C_goal
				case 2:
					ct = C_start
				}
				mz.cells[i].Type = ct
			}
		case mazeio.CELL_VALUE: // cell values
			for i, v := range e.Data {
				mz.cells[i].Value = v
			}
			mz.p.HasValues = true

		case mazeio.PATH:
			var r, gr, b int
			fmt.Sscanf(e.Description, "#%02x%02x%02x", &r, &gr, &b)
			idx := make([]int, len(e.Data))
			for i, v := range e.Data {
				if int(v) < 0 || int(v) >= len(mz.cells) {
					return ww, wh, errors.New("path cell index out of range")
				}
				idx[i] = int(v)
			}
			mz.addPath(idx, color.RGBA{uint8(r), uint8(gr), uint8(b), 0xff})
		}
	}
	g.maze = mz
	return
}

func (g *Game) Savemaze(jsonfilename string) error {
	// generate a maze configuration
	writemaze := new(mazeio.Mazedata)
	writemaze.Title = "MazeIO Output"
	writemaze.Author = "default"
	writemaze.Description = ""
	writemaze.M = int32(g.maze.p.M)
	writemaze.N = int32(g.maze.p.N)
	newelement := new(mazeio.Mazeelement)

	// write wall types
	newelement.Type = mazeio.WALL
	newelement.Description = ""
	newelement.Data = []float32{}
	for _, w := range g.maze.walls {
		var wt float32
		switch w.Type {
		case W_none:
			wt = 0
		case W_latent:
			wt = 1
		case W_observed:
			wt = 2
		case W_phantom:
			wt = 3
		}
		newelement.Data = append(newelement.Data, wt)
	}
	writemaze.Elements = append(writemaze.Elements, *newelement)

	// write cell types
	newelement.Type = mazeio.CELL_TYPE
	newelement.Description = ""
	newelement.Data = []float32{}
	for _, c := range g.maze.cells {
		var ct float32
		switch c.Type {
		case C_none:
			ct = 0
		case C_goal:
			ct = 1
		case C_start:
			ct = 2
		}
		newelement.Data = append(newelement.Data, ct)
	}
	writemaze.Elements = append(writemaze.Elements, *newelement)

	// write cell values
	// but only if the values have been manually adjusted
	// vs. left at default (0)
	if g.maze.p.HasValues {
		newelement.Type = mazeio.CELL_VALUE
		newelement.Description = ""
		newelement.Data = []float32{}
		for _, v := range g.maze.cells {
			newelement.Data = append(newelement.Data, v.Value)
		}
		writemaze.Elements = append(writemaze.Elements, *newelement)
	}

	// write paths
	for _, p := range g.maze.paths {
		e := mazeio.Mazeelement{
			Type:        mazeio.PATH,
			Description: fmt.Sprintf("#%02x%02x%02x", p.Color.R, p.Color.G, p.Color.B),
			Data:        make([]float32, len(p.Cellnums)),
		}
		for i, c := range p.Cellnums {
			e.Data[i] = float32(c)
		}
		writemaze.Elements = append(writemaze.Elements, e)
	}

	// write the maze configuration to json
	err := mazeio.Writejsonmaze(jsonfilename, *writemaze)
	if err != nil {
		return err
	}
	log.Printf("Wrote maze state to %v\n", jsonfilename)
	return nil
}

// thin wrapper for Addagent method on Maze
// TODO: this is pretty hackish
func (g *Game) Addagent(cellnum int, theta int, color color.RGBA, visible bool) (err error) {
	err = g.maze.Addagent(cellnum, theta, color, visible)
	return
}

func (g *Game) Newmaze(m, n int) (ww int, wh int, err error) {

	// default values
	ww = 0
	wh = 0
	err = nil

	p := new(Mazeparams)
	p.Setparams(m, n, ww)
	mz, err := NewMaze(g.mode, *p)
	if err != nil {
		return
	}
	ww = p.WW
	wh = p.WH
	g.maze = mz
	return
}

func Newgame(newmode Mazemode) (*Game, error) {

	// check mode selection
	// TODO: handle enum more flexibly?
	if newmode < M_mazegen || newmode > M_mazesim {
		return new(Game), errors.New("invalid mode selection, must be 0 (maze generator) or 1 (maze simulator)")
	}

	g := new(Game)
	g.mode = newmode
	return g, nil
}

// handle mouse clicks in maze generator
// TODO: mouse (x,y) lookup is SUPER INEFFICIENT! Replace with a mapping: (x interval, y interval) -> cell or wall index
func (g *Game) Mazegenhandler() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()

		// search walls first
		for i, l := range g.maze.walls {
			if (float32(x) >= l.Xmin) && (float32(x) <= l.Xmax) && (float32(y) >= l.Ymin) && (float32(y) <= l.Ymax) {
				switch l.Type {
				case W_none:
					g.maze.walls[i].Type = W_observed
				case W_observed:
					g.maze.walls[i].Type = W_none
				}
				break
			}
		}

		// now search cells
		for i, c := range g.maze.cells {
			if (float32(x) > c.Xmin) && (float32(x) < c.Xmax) && (float32(y) > c.Ymin) && (float32(y) < c.Ymax) {
				if c.Type == C_none {
					g.maze.cells[i].Type = C_goal
				} else {
					g.maze.cells[i].Type = C_none
				}
				break
			}
		}

	}
	return nil
}

func (g *Game) Update() error {
	var err error
	switch g.mode {
	case M_mazegen:
		err = g.Mazegenhandler()
	}
	if err != nil {
		return err
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.maze.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {

	// fit the maze (aspect-correct) inside the window
	fw, fh := g.maze.p.fitSize(outsideWidth, outsideHeight)
	// Setparams sizes cells from the dimension of the larger maze axis
	windowsize := fh
	if g.maze.p.N >= g.maze.p.M {
		windowsize = fw
	}

	// handle layout changes
	if g.maze.p.OutsideWidth != outsideWidth || g.maze.p.OutsideHeight != outsideHeight {
		g.maze.p.OutsideWidth = outsideWidth
		g.maze.p.OutsideHeight = outsideHeight
		g.maze.p.Setparams(g.maze.p.M, g.maze.p.N, windowsize)
		g.maze.UpdateMaze()
		log.Println("Layout changed: ", outsideWidth, " x ", outsideHeight)
	}

	return fw, fh
}

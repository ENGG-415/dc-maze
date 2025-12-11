// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"errors"
	"image"
	"image/color"
	"log"
	"math"

	"github.com/ENGG-415/dc-tools/mazeio"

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
	image              *ebiten.Image
	maze               *Maze
	mode               Mazemode
	lastEnforcedWidth  int // track last window size we enforced to avoid redundant SetWindowSize calls
	lastEnforcedHeight int
}

type Mazemode int

const (
	M_mazegen Mazemode = iota
	M_mazesim
)

// irritatingly we need this to draw lines
var (
	whiteImage = ebiten.NewImage(3, 3)

	// whiteSubImage is an internal sub image of whiteImage.
	// Use whiteSubImage at DrawTriangles instead of whiteImage in order to avoid bleeding edges.
	whiteSubImage = whiteImage.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
)

// GetDefaultWindowSize returns the initial window size as 75% of monitor height
func GetDefaultWindowSize() int {
	m := ebiten.Monitor()
	_, mh := m.Size()
	return (mh * 3) / 4 // 75% of monitor height
}

func (g *Game) Loadmaze(jsonfilename string) (ww int, wh int, err error) {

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
		case 0: // wall types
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
				if mz.mode == M_mazesim && wt != W_none {
					wt = W_latent
				}
				mz.walls[i].Type = wt
			}
		case 100: // cell types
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
		case 101: // cell values
			for i, v := range e.Data {
				mz.cells[i].Value = v
			}
		}
	}
	g.maze = mz
	return
}

func (g *Game) Savemaze(jsonfilename string) error {
	// generate a maze configuration
	writemaze := new(mazeio.Mazedata)
	writemaze.Title = "test output"
	writemaze.Author = "kokko"
	writemaze.Description = ""
	writemaze.M = int32(g.maze.p.M)
	writemaze.N = int32(g.maze.p.N)
	newelement := new(mazeio.Mazeelement)

	// wall types
	newelement.Type = 0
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

	// cell types
	newelement.Type = 100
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

	// TODO: WRITE OUT CELL VALUES

	// write the maze configuration to json
	err := mazeio.Writejsonmaze(jsonfilename, *writemaze)
	if err != nil {
		return err
	}
	return nil
}

// thin wrapper for Addagent method on Maze
// TODO: this is pretty hackish
func (g *Game) Addagent(cellnum int, theta int, color color.RGBA, visible bool) {
	g.maze.Addagent(cellnum, theta, color, visible)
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
	g.image = new(ebiten.Image)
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

	// enforce square window by checking current size and setting if needed
	ww, wh := ebiten.WindowSize()
	if ww != wh {
		// Use the calculated maze size (WW/WH are already optimized for the maze)
		sqsize := min(g.maze.p.WW, g.maze.p.WH)
		// Ensure even size to avoid odd pixel rows
		sqsize = sqsize - (sqsize % 2)
		if g.lastEnforcedWidth != sqsize || g.lastEnforcedHeight != sqsize {
			ebiten.SetWindowSize(sqsize, sqsize)
			g.lastEnforcedWidth = sqsize
			g.lastEnforcedHeight = sqsize
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.maze.Draw(screen)
}

// TODO: resizing is still a bit wonky
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {

	// get square size - take the minimum of width and height to maintain square aspect ratio
	windowsize := min(outsideWidth, outsideHeight)

	// handle layout changes
	if g.maze.p.OutsideWidth != outsideWidth || g.maze.p.OutsideHeight != outsideHeight {
		g.maze.p.OutsideWidth = outsideWidth
		g.maze.p.OutsideHeight = outsideHeight
		g.maze.p.Setparams(g.maze.p.M, g.maze.p.N, windowsize)
		g.maze.UpdateMaze()
		log.Println("Layout changed: ", outsideWidth, " x ", outsideHeight)
	}

	return windowsize, windowsize
}

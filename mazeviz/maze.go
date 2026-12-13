// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"errors"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type Mazeparams struct {
	M             int
	N             int
	CSZ           int
	CSP           int
	CSK           int
	WW            int
	WH            int
	OutsideHeight int
	OutsideWidth  int
}

type Interval struct {
	Start float32
	End   float32
	Index int
}

type Maze struct {
	p      Mazeparams
	mode   Mazemode //TODO: avoid duplicating this flag? (used in both Game and Maze...)
	cells  []Cell
	walls  []Wall
	agents []Agent
	paths  []Path
}

// add a path (e.g. to show where robot went in the maze)
func (m *Maze) addPath(cellindices []int, color color.RGBA) error {
	path := new(Path)

	for _, cidx := range cellindices {
		path.Cellnums = append(path.Cellnums, cidx)
		path.X = append(path.X, m.cells[cidx].CX)
		path.Y = append(path.Y, m.cells[cidx].CY)
	}
	path.Width = float32(m.p.CSP)
	path.Color = color
	m.paths = append(m.paths, *path)
	return nil
}

// toggle wall state to W_observed for some list of walls
func (m *Maze) setWallsObserved(wallidx []int) error {
	for _, idx := range wallidx {
		if idx < 0 || idx > (len(m.walls)-1) {
			return errors.New("invalid wall index")
		}
		m.walls[idx].Type = W_observed
	}
	return nil
}

// get wall indices and types relative to an agent
// slice order: FWD, RIGHT, REV, LEFT
func (m *Maze) getAgentWallState(agentidx int) (agentwallidx []int, agentwalltype []Walltype, err error) {
	agentwallidx = make([]int, 4)
	agentwalltype = make([]Walltype, 4)
	err = nil

	// make sure agent index is valid
	if agentidx < 0 || agentidx > (len(m.agents)-1) {
		err = errors.New("invalid agent index")
		return
	}

	// get wall indices for current cell
	cellwallidx, _, err := m.getCellWallState(m.agents[agentidx].Cellnum)
	if err != nil {
		return
	}

	// permute (cycle) wall indices so they are expressed relative to agent
	// TODO: we can be smarter about this!
	switch m.agents[agentidx].ThetaDeg {
	case 0:
		agentwallidx[0] = cellwallidx[0] // FWD   =  NORTH
		agentwallidx[1] = cellwallidx[1] // RIGHT =  EAST
		agentwallidx[2] = cellwallidx[2] // REV   =  SOUTH
		agentwallidx[3] = cellwallidx[3] // LEFT  =  WEST
	case 90:
		agentwallidx[0] = cellwallidx[1] // FWD   =  EAST
		agentwallidx[1] = cellwallidx[2] // RIGHT =  SOUTH
		agentwallidx[2] = cellwallidx[3] // REV   =  WEST
		agentwallidx[3] = cellwallidx[0] // LEFT  =  NORTH
	case 180:
		agentwallidx[0] = cellwallidx[2] // FWD   =  SOUTH
		agentwallidx[1] = cellwallidx[3] // RIGHT =  WEST
		agentwallidx[2] = cellwallidx[0] // REV   =  NORTH
		agentwallidx[3] = cellwallidx[1] // LEFT  =  EAST
	case 270:
		agentwallidx[0] = cellwallidx[3] // FWD   =  NORTH
		agentwallidx[1] = cellwallidx[0] // RIGHT =  EAST
		agentwallidx[2] = cellwallidx[1] // REV   =  SOUTH
		agentwallidx[3] = cellwallidx[2] // LEFT  =  WEST
	}

	// update order of wall types
	// TODO: we don't really need to pull these again from the []walls slice
	agentwalltype[0] = m.walls[agentwallidx[0]].Type
	agentwalltype[1] = m.walls[agentwallidx[1]].Type
	agentwalltype[2] = m.walls[agentwallidx[2]].Type
	agentwalltype[3] = m.walls[agentwallidx[3]].Type

	// done
	return

}

// get  wall indices and types relative to a cell
// slice order: NORTH, EAST, SOUTH, WEST
func (m *Maze) getCellWallState(cellidx int) (cellwallidx []int, cellwalltype []Walltype, err error) {
	cellwallidx = make([]int, 4)
	cellwalltype = make([]Walltype, 4)
	err = nil

	row, col, err := m.cell2rowcol(cellidx)
	if err != nil {
		return
	}
	cellwallidx[1] = (2*m.p.M+1)*(col+1) + row  // EAST
	cellwallidx[3] = (2*m.p.M+1)*col + row      // WEST
	cellwallidx[0] = cellwallidx[3] + m.p.M + 1 // NORTH
	cellwallidx[2] = cellwallidx[0] - 1         // SOUTH

	for i, widx := range cellwallidx {
		cellwalltype[i] = m.walls[widx].Type
	}

	// done
	return
}

func (m *Maze) cell2rowcol(cellidx int) (row int, col int, err error) {
	err = nil
	row = 0
	col = 0
	if cellidx < 0 || cellidx > (m.p.M*m.p.N-1) {
		err = errors.New("invalid cell index")
	}
	col = int(math.Floor((float64(cellidx) / float64(m.p.M))))
	row = int(math.Mod(float64(cellidx), float64(m.p.M)))
	return
}

func (m *Maze) Addagent(cellnum int, theta int, color string, visible bool) (err error) {

	if cellnum < 0 || cellnum >= m.p.M*m.p.N {
		log.Fatal("agent cell index out of bounds")
	}

	a := new(Agent)
	rgbColor, err := ParseColor(color)
	if err != nil {
		log.Printf("Error parsing color': %v\n", err)
	}
	a.ThetaDeg = theta
	a.Cellnum = cellnum
	a.Color = rgbColor
	a.Visible = visible
	log.Printf("RGB Color: %v\n", rgbColor)
	a.UpdateGeometry(m.p)
	m.agents = append(m.agents, *a)
	return
}

func (m *Maze) Draw(screen *ebiten.Image) {

	// draw cells first
	for _, c := range m.cells {
		c.Draw(screen)
	}

	// draw non-existant walls next
	for _, w := range m.walls {
		if w.Type == W_none {
			w.Draw(screen)
		}
	}

	// draw latent walls
	for _, w := range m.walls {
		if w.Type == W_latent {
			w.Draw(screen)
		}
	}

	// finally draw true walls that have been observed
	for _, w := range m.walls {
		if w.Type == W_observed {
			w.Draw(screen)
		}
	}

	// draw paths
	for _, p := range m.paths {
		p.Draw(screen)
	}

	// and draw agents
	for _, a := range m.agents {
		a.Draw(screen)
	}

	// TODO: show phantom walls? (walls assumed based on sensor input but not actually walls)
}

// TODO: ALL OF THIS MATH SHOULD HAPPEN IN UPDATE FUNCTION RATHER THAN AT CREATION TIME
// SO THAT WE CAN SCALE THE WHOLE DEAL WITH THE WINDOW SIZE
func NewMaze(mode Mazemode, p Mazeparams) (*Maze, error) {
	m := new(Maze)

	celltextinit(math.Round(float64(p.CSZ) / 3))
	m.p = p
	m.mode = mode

	// add all the cells (in the correct order!)
	for cellIdx := 0; cellIdx < p.M*p.N; cellIdx++ {
		c := new(Cell)
		c.Cellnum = cellIdx
		c.UpdateGeometry(p)
		c.Color = color.RGBA{0x50, 0x50, 0x50, 0xff}
		c.Type = C_none
		if m.mode == M_mazesim {
			c.Showtext = true
		}
		m.cells = append(m.cells, *c)
	}

	// add all the walls (in the correct order!)
	for col := 0; col <= p.N; col++ {

		basenode := col * (p.M + 1)

		// add column of vertical walls
		for topIdx := 1; topIdx <= p.M; topIdx++ {
			w := new(Wall)
			w.NodeA = basenode + topIdx
			w.NodeB = basenode + topIdx - 1
			w.Type = W_none
			w.UpdateGeometry(p)
			m.walls = append(m.walls, *w)
		}

		// add horizontal walls if not at the last column
		if col < p.N {
			for leftIdx := basenode; leftIdx <= (basenode + p.M); leftIdx++ {
				w := new(Wall)
				w.NodeA = leftIdx
				w.NodeB = leftIdx + p.M + 1
				w.Type = W_none
				w.UpdateGeometry(p)
				m.walls = append(m.walls, *w)
			}
		}
	}

	// return maze
	return m, nil
}

func (m *Maze) UpdateMaze() {
	for i := range m.cells {
		m.cells[i].UpdateGeometry(m.p)
	}
	for i := range m.walls {
		m.walls[i].UpdateGeometry(m.p)
	}
	for i := range m.agents {
		m.agents[i].UpdateGeometry(m.p)
	}

	// updating paths is a bit different because cell information is needed
	// we could re-code the cell mapping math in Path, but easier just to pull from Cell
	// TODO: add helper functions to calculate all cell/maze geometry
	for i := range m.paths {
		for cellIdx := 0; cellIdx < len(m.paths[i].Cellnums); cellIdx++ {
			cidx := m.paths[i].Cellnums[cellIdx]
			m.paths[i].X[cellIdx] = m.cells[cidx].CX
			m.paths[i].Y[cellIdx] = m.cells[cidx].CY
		}
		m.paths[i].Width = float32(m.p.CSP)
	}
}

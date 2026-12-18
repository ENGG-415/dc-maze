// Author: M. Kokko
// Updated 05-Jan-2025
package mazeviz

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"regexp"

	"github.com/ENGG-415/dc-maze/mazeconnect"
)

func (g *Game) RemoteAddPath(params mazeconnect.RemoteParams, ret *int) error {
	intslice := make([]int, len(params.Data))
	for i, cidx := range params.Data {
		intslice[i] = int(cidx)
	}
	g.maze.addPath(intslice, params.Color)
	return nil
}

func (g *Game) RemoteTurnAgent(params mazeconnect.RemoteParams, ret *int) error {

	// make sure agent idx is valid
	if params.AgentID < 0 || params.AgentID > (len(g.maze.agents)-1) {
		return errors.New("invalid agent index")
	}

	// validate turn angle
	if params.TurnDeg != 90 && params.TurnDeg != -90 {
		return errors.New("invalid turn angle, must be +/- 90 deg ONLY")
	}

	// update angle
	currentangledeg := g.maze.agents[params.AgentID].ThetaDeg
	newangledeg := currentangledeg + params.TurnDeg
	switch {
	case newangledeg < 0:
		newangledeg += 360
	case newangledeg > 270:
		newangledeg -= 360
	}

	// this should be fine, but we'll double check
	if newangledeg != 0 && newangledeg != 90 && newangledeg != 180 && newangledeg != 270 {
		return errors.New("computed an invalid theta")
	}

	// actualy update the agent angle
	g.maze.agents[params.AgentID].ThetaDeg = newangledeg

	// done
	return nil
}

func (g *Game) RemoteStepAgent(params mazeconnect.RemoteParams, ret *int) error {

	// validate agent index
	if params.AgentID < 0 || params.AgentID > (len(g.maze.agents)-1) {
		return errors.New("invalid agent index")
	}

	// validate step size
	if params.StepSize != 1 {
		return errors.New("invalid step size = must be 1 for now")
	}

	// get local wall state
	_, agentwalltype, err := g.maze.getAgentWallState(params.AgentID)
	if err != nil {
		return err
	}

	// don't allow driving into a wall
	if agentwalltype[0] != W_none {
		return errors.New("sorry, cannot drive into a wall")
	}

	// now we can move, preserving orientation
	currentcellidx := g.maze.agents[params.AgentID].Cellnum
	var newcellidx int
	switch g.maze.agents[params.AgentID].ThetaDeg {
	case 0:
		newcellidx = currentcellidx + 1
	case 90:
		newcellidx = currentcellidx + g.maze.p.M
	case 180:
		newcellidx = currentcellidx - 1
	case 270:
		newcellidx = currentcellidx - g.maze.p.M
	default:
		return errors.New("invalid theta found in existing agent state")
	}

	// make sure we're not trying to drive off the maze
	if newcellidx < 0 || newcellidx > (len(g.maze.cells)-1) {
		return errors.New("nope, you can't drive off the maze, sorry - but there SHOULD be a wall here")
	}

	// now acutally update agent
	// don't forget that the agent isn't aware of its surroundings
	// so we need to tell it CellX and CellY
	g.maze.agents[params.AgentID].Cellnum = newcellidx
	g.maze.agents[params.AgentID].CellX = g.maze.cells[newcellidx].CX
	g.maze.agents[params.AgentID].CellY = g.maze.cells[newcellidx].CY

	// done
	return nil
}

// set cell values for display purposes
func (g *Game) RemoteSetCellValues(params mazeconnect.RemoteParams, ret *int) error {

	// validate agent index
	if params.AgentID < 0 || params.AgentID > (len(g.maze.agents)-1) {
		return errors.New("invalid agent index")
	}

	// validate cell list length
	if len(params.Data) != len(g.maze.cells) {
		return errors.New("incorrect cell list length")
	}

	// set cell values
	for i, cv := range params.Data {
		g.maze.cells[i].Value = cv
	}
	g.maze.p.HasValues = true
	g.maze.UpdateMaze()
	return nil
}

func (g *Game) RemoteAddAgent(state mazeconnect.RemoteAgentState, agentid *int) (err error) {

	// set agent state appropriately
	if state.ThetaDeg != 0 && state.ThetaDeg != 90 && state.ThetaDeg != 180 && state.ThetaDeg != 270 {
		return errors.New("invalid theta")
	}

	err = g.Addagent(state.CellIdx, state.ThetaDeg, state.Color, state.Visible)
	if err != nil {
		return err
	}

	*agentid = len(g.maze.agents) - 1
	state.AgentID = *agentid
	log.Printf("New agent ID: %v\n", *agentid)

	return err
}

func (g *Game) RemoteSetAgentState(state mazeconnect.RemoteAgentState, ret *int) error {

	// make sure agent idx is valid
	if state.AgentID < 0 || state.AgentID > (len(g.maze.agents)-1) {
		return fmt.Errorf("invalid agent index (%v)", state.AgentID)
	}

	// set agent state appropriately
	if state.ThetaDeg != 0 && state.ThetaDeg != 90 && state.ThetaDeg != 180 && state.ThetaDeg != 270 {
		return errors.New("invalid theta")
	}
	g.maze.agents[state.AgentID].Cellnum = state.CellIdx
	g.maze.agents[state.AgentID].CellX = g.maze.cells[state.CellIdx].CX
	g.maze.agents[state.AgentID].CellY = g.maze.cells[state.CellIdx].CY
	g.maze.agents[state.AgentID].ThetaDeg = state.ThetaDeg

	// set color! (forgot this the first time around)
	g.maze.agents[state.AgentID].Color = state.Color

	// set flag to draw agent
	g.maze.agents[state.AgentID].Visible = state.Visible

	return nil

}

// toggle visibility of an agent
func (g *Game) RemoteToggleAgentState(agentid int, ret *int) error {

	if g.maze.agents[agentid].Visible {
		g.maze.agents[agentid].Visible = false
	} else {
		g.maze.agents[agentid].Visible = true
	}

	return nil
}
func (g *Game) RemoteObserveAgentWalls(params mazeconnect.RemoteParams, ret *[]int) error {

	// validate agent index
	if params.AgentID < 0 || params.AgentID > (len(g.maze.agents)-1) {
		return errors.New("invalid agent ID")
	}

	// get wall indices and types
	agentwallidx, agentwalltype, err := g.maze.getAgentWallState(params.AgentID)
	if err != nil {
		return err
	}
	//fmt.Printf("Wall indices relative to agent: %v\n", agentwallidx)
	//fmt.Printf("Wall types relative to agent: %v\n", agentwalltype)

	// set walls to be observed in simulator
	wallsobserved := make([]int, 0)
	for i, widx := range agentwallidx {
		if agentwalltype[i] != 0 {
			wallsobserved = append(wallsobserved, widx)
		}
	}
	g.maze.setWallsObserved(wallsobserved)

	// set return
	returnwalls := make([]int, len(agentwalltype))
	for i, wt := range agentwalltype {
		if wt != W_none {
			returnwalls[i] = 1
		} else {
			returnwalls[i] = 0
		}
	}
	*ret = returnwalls

	return nil
}

func (g *Game) RemoteSaveMaze(filename string, ret *int) error {
	return g.Savemaze(filename)
}

// serve up our RPCs
func ServeRPCs(g *Game, port string) error {

	var fourDigits = regexp.MustCompile(`^[0-9]{4}$`)
	if !fourDigits.MatchString(port) {
		return fmt.Errorf("Invalid port %q: expected four digits", port)
	}

	rpc.Register(g)
	rpc.HandleHTTP()
	l, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Error listening - is the server already running?")
		return err
	}
	go http.Serve(l, nil)
	log.Printf("RPCs are being served on port %v\n", port)
	return nil
}

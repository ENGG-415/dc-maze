// the mazeconnect package is your interface to both:
// * maze simulator for testing algorithms and displaying locally on your screen
// * hardware robots navigating the physical maze (this functionality coming soon!)
package mazeconnect

import (
	"errors"
	"fmt"
	"image/color"
	"net"
	"net/rpc"
	"regexp"
	"time"
)

type ConnectMode int

type RemoteParams struct {
	AgentID  int
	StepSize int // [# cells] +: forward, -:backward, 0: no step, just return
	TurnDeg  int // 90 or -90 ONLY
	Color    color.RGBA
	Data     []float32
}

type RemoteAgentState struct {
	AgentID  int
	CellIdx  int
	ThetaDeg int
	Color    color.RGBA
	Visible  bool
}

type RemoteReturn struct {
	CellID int
}

const (
	M_simulator ConnectMode = iota
	M_hardware
)

type MazeConnection struct {
	mode       ConnectMode
	port       string
	rpcclient  *rpc.Client
	socketconn net.Conn      // TODO add checks to mke sure we've connected
	hwdelay    time.Duration // default = 0
}

// set hardware delay in milliseconds to allow TAs to move robots, etc.
// between function calls
// note: this essentially blocks each hardware function for specified duration
// but does not affect the default PC <-> MCU timeout
func (mc *MazeConnection) SetHWDelay(delay_ms int64) (err error) {

	// ensure hardware mode
	if mc.mode != M_hardware {
		return fmt.Errorf("cannot set delay in simulator mode")
	}

	mc.hwdelay = time.Duration(delay_ms) * time.Millisecond
	return nil
}

// set port to connect to simulator on
// this must be called BEFORE Init() which will try to invoke a connection
// on the port set or port 1234 by default
func (mc *MazeConnection) SetSimulatorPort(port string) (err error) {

	// ensure simulator mode
	if mc.mode != M_simulator {
		return fmt.Errorf("Cannot set port in non-simulator mode")
	}

	// ensure correct port format
	var fourDigits = regexp.MustCompile(`^[0-9]{4}$`)
	if !fourDigits.MatchString(port) {
		return fmt.Errorf("Invalid port %q: expected four digits", port)
	}

	// set port variable
	mc.port = port
	return
}

// initialize connection to maze simulator or hardware agent
func (mc *MazeConnection) Init(mode ConnectMode) (err error) {

	// validate mode
	if mode != M_simulator && mode != M_hardware {
		return errors.New("invalid mode: only M_simulator implemented currently")
	}
	mc.mode = mode

	// now handle actual initialization
	switch mc.mode {
	case M_simulator:
		err = mc.sim_init()
	case M_hardware:
		err = mc.hw_init()
	default:
		err = errors.New("cannot initialize connection in requested mode")
	}
	return
}

// add an agent
// this only applies to the simulator
func (mc *MazeConnection) AddAgent(cellid int, thetadeg int, color color.RGBA, visible bool) (agentid int, err error) {
	switch mc.mode {
	case M_simulator:
		agentid, err = mc.sim_addagent(cellid, thetadeg, color, visible)
	default:
		err = errors.New("cannot add agent in this mode")
	}
	return
}

// set agent state (location, orientation, color, visibility)
// this only applies to the simulator
func (mc *MazeConnection) SetAgentState(agentid int, cellid int, thetadeg int, color color.RGBA, visible bool) (err error) {
	switch mc.mode {
	case M_simulator:
		err = mc.sim_setagentstate(agentid, cellid, thetadeg, color, visible)
	default:
		err = errors.New("cannot set agent state in this mode")
	}
	return
}

// toggle visibility of an agent
// this only applies to the simulator
func (mc *MazeConnection) ToggleAgentVisibility(agentid int) (err error) {
	err = nil
	switch mc.mode {
	case M_simulator:
		err = mc.sim_toggleagentvisibility(agentid)
	default:
		err = errors.New("cannot toggle agent visibility in this mode")
	}
	return
}

// observe walls surrounding agent
// this applies to maze simulator and hardware agent
// agentid is ignored in the hardware maze
// return booleans (1=wall, 0=no wall): [Front Right Back Left] all relative to agent
func (mc *MazeConnection) ObserveWalls(agentid int) (wallstate []int, err error) {
	err = nil
	wallstate = make([]int, 0)
	switch mc.mode {
	case M_simulator:
		wallstate, err = mc.sim_observewalls(agentid)
	case M_hardware:
		wallstate, err = mc.hw_observewalls()
	default:
		err = errors.New("cannot observe walls in this mode")
	}
	return
}

// set numerical values displayed in cells
// this only applies to the simulator
func (mc *MazeConnection) SetCellValues(cv []float32) (err error) {
	switch mc.mode {
	case M_simulator:
		err = mc.sim_setcellvalues(cv)
	default:
		err = errors.New("cannot set cell values in this mode")
	}
	return
}

// step an agent one cell forward
// this applies to maze simulator and hardware agent
// agentid is ignored in the hardware maze
func (mc *MazeConnection) StepForward(agentid int) (err error) {
	switch mc.mode {
	case M_simulator:
		err = mc.sim_stepforward(agentid)
	case M_hardware:
		err = mc.hw_stepforward()
	default:
		err = errors.New("cannot step forward in this mode")
	}
	return
}

// turn an agent left
// this applies to maze simulator and hardware agent
// agentid is ignored in the hardware maze
func (mc *MazeConnection) TurnLeft(agentid int) (err error) {
	switch mc.mode {
	case M_simulator:
		err = mc.sim_turnleft(agentid)
	case M_hardware:
		err = mc.hw_turnleft()
	default:
		err = errors.New("cannot turn left in this mode")
	}
	return
}

// turn an agent right
// this applies to maze simulator and hardware agent
// agentid is ignored in the hardware maze
func (mc *MazeConnection) TurnRight(agentid int) (err error) {
	switch mc.mode {
	case M_simulator:
		err = mc.sim_turnright(agentid)
	case M_hardware:
		err = mc.hw_turnright()
	default:
		err = errors.New("cannot turn right in this mode")
	}
	return
}

// add a path line to the maze display
// this only applies the simulator
func (mc *MazeConnection) AddPath(cellindices []int, color color.RGBA) (err error) {
	switch mc.mode {
	case M_simulator:
		err = mc.sim_addpath(cellindices, color)
	default:
		err = errors.New("cannot add a path in this mode")
	}
	return
}

// retrieve debug data from the hardware agent
// this only applies in hardware mode
func (mc *MazeConnection) RetrieveDebugData() (debugstr string, err error) {
	err = nil
	switch mc.mode {
	case M_hardware:
		debugstr, err = mc.hw_retrievedebugdata()
	default:
		err = errors.New("no debug data to retrieve in this mode")
	}
	return
}

// save maze state to JSON file
// this only applies to the simulator
func (mc *MazeConnection) SaveMaze(filename string) (err error) {
	err = nil
	switch mc.mode {
	case M_simulator:
		err = mc.sim_savemaze(filename)
	default:
		err = errors.New("cannot save maze in this mode")
	}
	return
}

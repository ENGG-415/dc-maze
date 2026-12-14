// mazedemo.go
//
// This program demonstrates how you can write Go code to control a virtual agent in the maze simulator
// Note: this program includes no maze mapping logic, it just demonstrates calling the key functions
// that you will want to use, e.g., for the flood fill assignment
//
// Author: M. Kokko
// Updated: 14-Dec-2025

package main

import (
	"dc-maze/mazecommon"
	"image/color"
	"io"
	"log"
	"os"
	"time"

	"github.com/ENGG-415/dc-tools/mazeconnect"
)

func main() {

	// variables
	var err error
	var wallstate []int
	waittime := 1 * time.Second

	// configure logging
	Logfid, err := os.OpenFile("log.txt", os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)
	if err != nil {
		log.Panicf("Could not create log file: %v\n", err)
	}
	defer Logfid.Close()
	mux := io.MultiWriter(os.Stdout, Logfid)
	log.SetOutput(mux)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	// TODO: when implementing flood fill, you may want to load the actual maze file here
	// using mazeio.Readjsonmaze() from "github.com/ENGG-415/dc-tools/mazeio"
	// to simply extract the maze dimensions (m x n) and the goal cell index
	// your flood fill implementation should not take as input the wall locations,
	// but you can assume you are starting in the lower left corner

	// connect to simulator
	// the mode parameter passed to conn.Init() is how you will switch
	// between the simulator and the hardware maze
	conn := new(mazeconnect.MazeConnection)
	err = conn.Init(mazeconnect.M_simulator)
	if err != nil {
		log.Fatalf("Connection error %v\n", err)
	}
	log.Println("Connection established")

	// set remote agent state (will work in simulator only!)
	//err = conn.SetAgentState(0, 0, 0, "red", true)
	_, err = conn.AddAgent(0, 0, mazecommon.White, true)
	if err != nil {
		log.Fatalf("Error adding agent: %v\n", err)
	}
	log.Println("Agent added")

	// wait
	time.Sleep(waittime)

	// observe walls
	wallstate, err = conn.ObserveWalls(0)
	if err != nil {
		log.Fatalf("Couldn't observe walls: %v\n", err)
	}
	log.Printf("Observed wall state (relative to agent [FWD RIGHT REV LEFT]): %v\n", wallstate)

	// wait
	time.Sleep(waittime)

	// set cell values
	// e.g. in flood fill you may want to display updated cell weights
	cv := []float32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24} // just cell indicies, for example....
	err = conn.SetCellValues(cv)
	if err != nil {
		log.Fatalf("Couldn't set cell values: %v\n", err)
	}
	log.Println("Set custom cell values (for display only)")

	// wait
	time.Sleep(waittime)

	// step forward
	err = conn.StepForward(0)
	if err != nil {
		log.Fatalf("Couldn't step agent: %v\n", err)
	}
	log.Println("Agent stepped one cell forward")

	// wait
	time.Sleep(waittime)

	// observe walls
	wallstate, err = conn.ObserveWalls(0)
	if err != nil {
		log.Fatalf("Couldn't observe walls: %v\n", err)
	}
	log.Printf("Observed wall state (relative to agent [FWD RIGHT REV LEFT]): %v\n", wallstate)

	// wait
	time.Sleep(waittime)

	// step forward again
	// note: this should FAIL because there is a wall ahead!
	// so we use log.Printf() rather than log.Fatalf() here
	// in general you should think about which errors you can handle
	// and how to do that...
	err = conn.StepForward(0)
	if err != nil {
		log.Printf("Couldn't step agent forward: %v\n", err)
	} else {
		log.Println("Agent stepped one cell forward")
	}

	// wait
	time.Sleep(waittime)

	// turn right
	err = conn.TurnRight(0)
	if err != nil {
		log.Fatalf("Couldn't turn agent right: %v\n", err)
	}
	log.Println("Turned agent to the right")

	// wait
	time.Sleep(waittime)

	// step forward
	err = conn.StepForward(0)
	if err != nil {
		log.Fatalf("Couldn't step agent: %v\n", err)
	}
	log.Println("Agent stepped one cell forward")

	// wait
	time.Sleep(waittime)

	// observe walls
	wallstate, err = conn.ObserveWalls(0)
	if err != nil {
		log.Fatalf("Couldn't observe walls: %v\n", err)
	}
	log.Printf("Observed wall state (relative to agent [FWD RIGHT REV LEFT]): %v\n", wallstate)

	// wait
	time.Sleep(waittime)

	// draw a path
	// e.g. when you finish flood fill and want to show the maze solution
	cellpath := []int{0, 1, 6}
	color := color.RGBA{0x00, 0x00, 0xff, 0xa0}
	err = conn.AddPath(cellpath, color)
	if err != nil {
		log.Fatalf("Couldn't add path to maze: %v", err)
	}
	log.Printf("Added path to maze")
}

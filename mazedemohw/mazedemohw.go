// mazedemo.go
//
// This program demonstrates how you can write Go code to control a virtual agent in the maze simulator
// Note: this program includes no maze mapping logic, it just demonstrates calling the key functions
// that you will want to use, e.g., for the flood fill assignment
//
// Author: M. Kokko
// Updated: 05-Jan-2025

package main

import (
	"log"
	"time"

	"github.com/ENGG-415/dc-tools/mazeconnect"
)

func main() {

	// variables
	var err error
	//var wallstate []int
	waittime := 1 * time.Second

	// connect to simulator
	// the mode parameter passed to conn.Init() is how you will switch
	// between the simulator and the hardware maze
	conn := new(mazeconnect.MazeConnection)

	//conn.SetAddr("192.168.88.227:2390") // for Mike testing at home
	err = conn.Init(mazeconnect.M_hardware)
	if err != nil {
		log.Fatalf("Connection error %v\n", err)
	}
	log.Println("Connection established!") // TODO: this isn't really true...

	for {
		/*
			// get debug data
			debugstr, err := conn.RetrieveDebugData()
			if err != nil {
				log.Printf("error: %v\n", err)
			}
			log.Printf("[DEBUG] %v\n", debugstr)

			time.Sleep(waittime)
			/**/
		/**/
		// step forward
		err = conn.StepForward(0)
		if err != nil {
			log.Fatalf("Couldn't step agent: %v\n", err)
		}
		log.Println("Agent stepped one cell forward")

		time.Sleep(waittime)
		/**/
		/*
				// observe walls
				wallstate, err := conn.ObserveWalls(0)
				if err != nil {
					log.Fatalf("Couldn't observe walls: %v\n", err)
				}
				log.Printf("Observed wall state (relative to agent [FWD RIGHT REV LEFT]): %v\n", wallstate)

				time.Sleep(waittime)
				/*
			// turn left
			err = conn.TurnLeft(0)
			if err != nil {
				log.Fatalf("Couldn't turn left with agent: %v\n", err)
			}
			log.Println("Agent turned left")

			time.Sleep(waittime)
			/*
			// turn right
			err = conn.TurnRight(0)
			if err != nil {
				log.Fatalf("Couldn't turn right with agent: %v\n", err)
			}
			log.Println("Agent turned right")

			time.Sleep(waittime)
			/**/
	}

}

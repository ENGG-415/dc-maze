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
	"bufio"
	"log"
	"os"
	"time"

	"github.com/ENGG-415/dc-tools/mazeconnect"
)

func main() {

	// variables
	var err error
	//var wallstate []int
	waittime := 5 * time.Second

	// connect to simulator
	// the mode parameter passed to conn.Init() is how you will switch
	// between the simulator and the hardware maze
	conn := new(mazeconnect.MazeConnection)

	var myaddr string
	file, err := os.Open("/etc/engg415-robot-ip.txt")
	if err != nil {
		log.Println("Couldn't open IP address file... using default.")
	} else {
		scanner := bufio.NewScanner(file)
		scanner.Split(bufio.ScanLines)
		scanner.Scan()
		myaddr = scanner.Text()
		log.Println("Read: ", myaddr)
		conn.SetAddr(myaddr)
	}

	//conn.SetAddr("192.168.88.225:2390")
	err = conn.Init(mazeconnect.M_hardware)
	if err != nil {
		log.Fatalf("Connection error %v\n", err)
	}
	log.Println("Connection established!")

	for {

		/**/
		// step forward
		err = conn.StepForward(0)
		if err != nil {
			log.Fatalf("Couldn't step agent: %v\n", err)
		}
		log.Println("Agent stepped one cell forward")

		/**/
		// observe walls
		wallstate, err := conn.ObserveWalls(0)
		if err != nil {
			log.Fatalf("Couldn't observe walls: %v\n", err)
		}
		log.Printf("Observed wall state (relative to agent [FWD RIGHT REV LEFT]): %v\n", wallstate)
		/**/

		// wait
		time.Sleep(waittime)
	}

	/*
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
	*/

}

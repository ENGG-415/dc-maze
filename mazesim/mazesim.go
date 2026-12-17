// mazesim.go
//
// This program leverages the mazeviz package to launch a maze simulation
// server on your local machine. The only thing you should really touch in this
// program is the Agent Initialization.
//
// Author: M. Kokko
// Updated: 05-Jan-2025

package main

import (
	"flag"
	"log"
	"regexp"

	"github.com/ENGG-415/dc-maze/mazeviz"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {

	// command line arguments
	iflag := flag.String("i", "", "name of input json file")
	pflag := flag.String("p", "1234", "port to serve RPCs on")
	kflag := flag.Bool("k", false, "keep stored state of maze (don't demote walls to latent)")

	flag.Parse()
	if *iflag == "" {
		*iflag = "defaultmaze.json"
		log.Println("No input maze specified, using default")
	}
	var fourDigits = regexp.MustCompile(`^[0-9]{4}$`)
	if !fourDigits.MatchString(*pflag) {
		log.Fatalf("Invalid port %q: expected four digits", *pflag)
	}

	// create a new game
	game, err := mazeviz.Newgame(mazeviz.M_mazesim)
	if err != nil {
		log.Fatal(err)
	}

	// load maze from json or specify default size
	ww, wh, err := game.Loadmaze(*iflag, *kflag)
	if err != nil {
		log.Fatalf("error loading maze: %v\n", err)
	}

	// for now manually add agent(s) and starting configurations
	// TODO: read this from a yaml file
	//game.Addagent(0, 0, color.RGBA{0x00, 0x00, 0xff, 0x50}, false)
	//game.Addagent(0, 0, color.RGBA{0x00, 0x00, 0x00, 0x50}, false)
	//game.Addagent(0, 0, color.RGBA{0xff, 0xff, 0xff, 0x50}, false)
	//game.Addagent(0, 0, color.RGBA{0xff, 0x00, 0xff, 0x50}, false)

	// make mazevis start serving RPCs
	mazeviz.ServeRPCs(game, *pflag)

	// configure window
	ebiten.SetWindowSize(ww, wh)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Maze Simulator")

	// run game
	if err = ebiten.RunGame(game); err != nil {
		log.Fatalf("error running game: %v\n", err)
	}

}

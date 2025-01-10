// mazesolver.go
//
// A simple DFS-based Micromouse maze solver for a 5x5 maze.
// It explores the maze, stores wall info, and stops once it hits the goal (cell 24).
//
// Author: Mostagir
// Date: 10-Jan-2025

package main

import (
	"dc-maze/mazeconnect"
	"image/color"
	"log"
	"time"
)

// Stores wall data for each cell (right, down, left, up)
var mazeWalls [25][4]bool

// Track the path of visited cells
var path []int

// Track orientations at each step (for backtracking)
var orientStack []int

// Marks cells as visited
var visited [25]bool

func main() {
	conn := new(mazeconnect.MazeConnection)
	if err := conn.Init(mazeconnect.M_simulator); err != nil {
		log.Fatalf("Connection error: %v\n", err)
	}
	log.Println("Connection established")

	// Start at cell 0, facing right (0 degrees)
	startCell := 0
	startOrient := 0 // 0 means facing right
	if err := conn.SetAgentState(0, startCell, orientToDegrees(startOrient)); err != nil {
		log.Fatalf("SetAgentState failed: %v\n", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Mark start cell as visited
	visited[startCell] = true
	path = append(path, startCell)
	orientStack = append(orientStack, startOrient)

	// Start the depth-first search
	if !dfs(conn, startCell, startOrient) {
		log.Println("Couldn’t find a path to the goal (cell 24).")
	} else {
		log.Println("Found the goal! Drawing the path on the maze...")
		_ = conn.AddPath(path, color.RGBA{0x00, 0xff, 0x00, 0xff})
	}
	log.Println("All done!")
}

// Explore the maze using DFS. Returns true if we find the goal.
func dfs(conn *mazeconnect.MazeConnection, cell, orient int) bool {
	if cell == 24 { // Goal reached
		return true
	}

	// If we haven’t recorded walls for this cell yet, do it now
	recordWalls(conn, cell, orient)

	// Try moving in all 4 directions (right, down, left, up)
	for dir := 0; dir < 4; dir++ {
		nextCell := getNextCell(cell, dir)
		// Skip if out of bounds, there's a wall, or we've been there already
		if nextCell < 0 || nextCell >= 25 || mazeWalls[cell][dir] || visited[nextCell] {
			continue
		}

		// Turn towards the desired direction
		newOrient, err := turnTo(conn, orient, dir)
		if err != nil {
			log.Printf("turnTo failed: %v\n", err)
			_, _ = turnTo(conn, newOrient, orient) // Turn back
			continue
		}

		// Try stepping forward
		if err := conn.StepForward(0); err != nil {
			log.Printf("StepForward failed: %v\n", err)
			_, _ = turnTo(conn, newOrient, orient) // Turn back
			continue
		}

		// Update state: we've successfully moved to the next cell
		if err := conn.SetAgentState(0, nextCell, orientToDegrees(dir)); err != nil {
			log.Printf("Failed to set agent state: %v\n", err)
		}

		visited[nextCell] = true
		path = append(path, nextCell)
		orientStack = append(orientStack, dir)

		time.Sleep(200 * time.Millisecond)

		// Keep exploring recursively
		if dfs(conn, nextCell, dir) {
			return true
		}

		// Backtrack if no path forward works
		orientStack = orientStack[:len(orientStack)-1]
		path = path[:len(path)-1]
		visited[nextCell] = false

		// Turn around and step back
		_, _ = turnTo(conn, dir, (dir+2)%4)
		if err := conn.StepForward(0); err != nil {
			log.Printf("Backtrack failed: %v\n", err)
		}
		_, _ = turnTo(conn, (dir+2)%4, orient)

		// Restore agent state to previous cell
		if err := conn.SetAgentState(0, cell, orientToDegrees(orient)); err != nil {
			log.Printf("Failed to restore state at cell %d: %v\n", cell, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// Observe walls and update wall data for this cell.
func recordWalls(conn *mazeconnect.MazeConnection, cell, orient int) {
	// Skip if we've already recorded walls for this cell
	for _, w := range mazeWalls[cell] {
		if w {
			return
		}
	}

	ws, err := conn.ObserveWalls(0)
	if err != nil {
		log.Printf("ObserveWalls failed: %v\n", err)
		return
	}

	// Adjust wall directions based on current orientation
	for i := 0; i < 4; i++ {
		realDir := (orient + i) % 4
		mazeWalls[cell][realDir] = (ws[i] == 1)
	}
}

// Turn towards the given direction with minimal turns.
// Returns the new orientation.
func turnTo(conn *mazeconnect.MazeConnection, currOrient, newOrient int) (int, error) {
	diff := (newOrient - currOrient + 4) % 4
	switch diff {
	case 1: // Turn right
		if err := conn.TurnRight(0); err != nil {
			return currOrient, err
		}
	case 2: // Turn around
		if err := conn.TurnRight(0); err != nil {
			return currOrient, err
		}
		if err := conn.TurnRight(0); err != nil {
			return currOrient, err
		}
	case 3: // Turn left
		if err := conn.TurnLeft(0); err != nil {
			return currOrient, err
		}
	}
	return newOrient, nil
}

// Get the next cell index based on direction (right, down, left, up)
func getNextCell(c, d int) int {
	switch d {
	case 0: // Right
		if (c+1)%5 != 0 {
			return c + 1
		}
	case 1: // Down
		if c < 20 {
			return c + 5
		}
	case 2: // Left
		if c%5 != 0 {
			return c - 1
		}
	case 3: // Up
		if c >= 5 {
			return c - 5
		}
	}
	return -1
}

// Convert orientation to degrees (0=right, 1=down, 2=left, 3=up)
func orientToDegrees(o int) int {
	return o * 90
}

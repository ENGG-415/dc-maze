# ENGG 415 Maze Tools
## Overview
This repository contains a set of maze tools that will allow you to test your Go programs in a simulator, in the hardware maze, and enable you to build your own maze configurations. This repository is part of the ENGG 415: Distributed Computing course at Dartmouth College.

## Module contents
* `mazeconnect`: Standardized interface functions allowing connections to both simulator and hardware maze
* `mazegen`: GUI tool for developing a maze configuration. Saves maze as `json` file
* `mazeio`: Tools to load and save maze configuration from/to `json` files
* `mazesim`: GUI tool for simulating maze. Loads maze configuration from json and allows control of virtual agents via `mazeconnect`
* `mazeviz`: Backend [Ebitengine](https://ebitengine.org/) implementation of graphics for maze generation and display

## Installation / Usage
* Installing the maze simulator:
  ```bash
  go install github.com/ENGG-415/dc-maze/mazesim@latest
  ```
* Installing the maze generator:
  ```bash
  go install github.com/ENGG-415/dc-maze/mazegen@latest
  ```
* Including `mazeconnect` in a Go program:
  ```go
  import "github.com/ENGG-415/dc-maze/mazeconnect"
  ```
* Including `mazeio` in a Go program:
  ```go
  import "github.com/ENGG-415/dc-maze/mazeio"
  ```

## Saving a screenshot from your maze simulation / display:
We have already built this into the Coursera Linux environment for you (pressing `q` with the maze open takes a screenshot, which you can then visualize with `eog FILENAME`). 

To enable this functionality on your local machine you will need to set an environment variable in your OS:
* General: Set environmental variable `EBITENGINE_SCREENSHOT_KEY=q` ([reference](https://ebitengine.org/en/documents/faq.html#How_can_I_take_a_screenshot?))
* Mac:
  ```zsh
  echo ‘export EBITENGINE_SCREENSHOT_KEY=q’ >> ~/.zshrc
  source ~/.zshrc
  ```
* Linux:
  ```bash
  echo ‘export EBITENGINE_SCREENSHOT_KEY=q’ >> ~/.bashrc
  source ~/.bashrc
  ```
* Windows (PowerShell, current session):
  ```powershell
  $env:EBITENGINE_SCREENSHOT_KEY="q"
  setx EBITENGINE_SCREENSHOT_KEY "q"
  ```

# ENGG 415 Maze Tools
## Overview
This is a set of maze tools that will allow you to test your Go programs in a simulator and will enable you to build your own mazes. This repository is also used for the first project programming assignment, where you will implement single-agent flood fill for a 5x5 maze in Go. This assignment is designed to increase your familiarity and ability to use some of the these tools, as we will use them throughout the term to supplement our hardware testing in the physical maze.

## Implementing Single Robot Flood Fill - Individual Assignment Instructions
Please read through the entirety of [the assignment instructions](https://drive.google.com/file/d/10rAYc4BqIV6h4KG18Sp-48P6todEb_fS/view?usp=sharing) before starting the assignment so you know what to expect, why you are doing this, and so you can budget your time.

>[!IMPORTANT]
>This is a fairly open-ended problem, so please know that it is normal and expected to have questions.
>
>Please do not hesistate to reach out and start on this assignment early enough that you can get help when you have questions. We will learn this material better (and more efficiently), if we talk to each other when we encounter material that we are having difficulty understanding or when bugs arise. A second set of eyes on a problem or a fresh perspective can save you quite a bit of time. Engineering is best practiced socially.
>
>While this is an individual assignment and you are responsible for your own work, we encourage you to talk to your peers and course staff if you get stuck or have questions (and of course, to cite your collaborators appropriately).
>
>We endeavor to solve hard problems in this course--so we should anticipate that we are going to get stuck sometimes. 

## Saving a screenshot from your maze simulation / display:
We have already built this into the Coursera Linux environment for you (pressing `q` with the maze open takes a screenshot, which you can then visualize with `eog FILENAME`). 

However, if you are trying to get this to run locally--you need to set an environment variable according to your OS:
* General: Set environmental variable EBITENGINE_SCREENSHOT_KEY=q ([reference](https://ebitengine.org/en/documents/faq.html#How_can_I_take_a_screenshot?))
* Linux: `export EBITENGINE_SCREENSHOT_KEY=q`
* Windows (PowerShell): `$env:EBITENGINE_SCREENSHOT_KEY="q"`

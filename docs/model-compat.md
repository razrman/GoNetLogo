# Models Library compatibility

Headless check of every model under `models/library` plus `models/Robby the Robot.nlogo`, using GoNetLogo's own loader and compiler. The library snapshot is the one added in PR #25 (615 `.nlogox` / `.nlogox3d` files), restored to the unmodified NetLogo Models Library at commit `bf0626a89358b48494066862843a91f36f2556cf`. GoNetLogo models, including Pianoroll, PianorollV2, the Beatbox copy with extra beats, and the files that used to live in `library/gonetlogotest`, sit directly in `models/gnl/` and are not part of this scan. The classic Robby file is a second copy of the library's Robby model, in the old `.nlogo` text format.

Reproduce the run from the repo root:

```bash
go run ./cmd/modelcheck -jobs 4 -timeout 4s -ticks 3 -seed 1
```

`go test ./...` does not scan the library. `MODELCHECK=1 go test ./cmd/modelcheck -run TestLibraryWhenEnabled` compiles every model and skips setup. The numbers below are from the full command: compile, then `setup` when that procedure exists, then up to three `go` calls. Each of those calls gives up after 4 seconds. The random seed is 1. A world longer than 256 patches on either side is compiled and not run (`nl.MaxWorldSide`).

**Compile** means the file loads, the code tab parses, and every button, monitor, and plot or pen setup/update command list parses against that program. An unknown command fails here. An unknown reporter usually does not: the parser treats it as a name, and the failure shows up when `setup` or `go` runs. A model is counted once, under its first error. Fixing that error can expose another, so a group's count is an upper bound on how many models that one change compiles by itself.

Five models hit the 4-second limit, four in `setup` and one in `go`. The halt check was enough for every other compiled model.

## Summary

| | |
| --- | ---: |
| Total models | 616 |
| File parse OK | 616 |
| Code tab OK | 579 |
| Compile OK | 579 |
| Compile failures | 37 |
| Setup OK | 521 |
| Setup failures | 17 |
| Setup timeouts | 4 |
| Go OK (3 ticks) | 486 |
| Go stopped early | 10 |
| Go failures | 16 |
| Go timeouts | 1 |
| World skipped | 11 |

All 616 files loaded. There is no `.nlogox` / `.nlogox3d` format failure in this snapshot. All 37 `.nlogox3d` files compile and run without error. 34 finish setup plus three `go` ticks; Neighborhoods Example 3D, Uniform Distribution on a Sphere Example 3D, and Maze 3D have no `go` procedure and finish `setup`.

Every compile failure is in the code tab. None is only in a button, monitor, or plot command.

Of the 579 that compiled, 551 define `setup` and 521 of those ran it. 17 failed in `setup`. 4 timed out in `setup`. 28 have no `setup` procedure. 11 compiled models were not run because the world is larger than 256 patches on one side (9 of those have a `setup` procedure). 486 models then completed three `go` ticks. 10 more called `go` and stopped themselves after one tick. 16 compiled and got through `setup` (or had no `setup`) but failed in `go`. 1 timed out in `go`. 530 compiled models reported neither a setup error nor a go error; that includes models with no `go` procedure and the 10 that stopped early.

Both Robby files compile and finish setup plus three ticks: `models/Robby the Robot.nlogo` and `models/library/Sample Models/Computer Science/Robby the Robot.nlogox`.

The `sound`, `palette`, `table`, and `bitmap` extensions, the 3D world, and the system dynamics models all compile and run in this scan.

## Compile failures, ranked

Rank is models in the group divided by a rough effort weight: **S = 1 hour, M = 4 hours, L = 16 hours**. The letter is the estimate from the task (S under an hour, M a few hours, L a day or more). The fix line is what it would take to get these models past the compiler.

| Rank | Group | Models | Effort | Models / hour | Examples | Fix |
| ---: | --- | ---: | --- | ---: | --- | --- |
| 1 | `csv` extension | 2 | M | 0.5 | `models/library/Code Examples/Extensions Examples/csv/CSV Example.nlogox`<br>`models/library/HubNet Activities/BeeSmart HubNet.nlogox` | Accept `csv:name` and add the readers and writers these models call. |
| 2 | `rnd` extension | 2 | M | 0.5 | `models/library/Code Examples/Extensions Examples/rnd/Rnd Example.nlogox`<br>`models/library/Sample Models/Biology/Evolution/Baldwin Effect.nlogox` | Accept `rnd:name` and add the weighted-random reporters these models call. |
| 3 | `__check-syntax` | 2 | M | 0.5 | `models/library/HubNet Activities/Unverified/Gridlock Alternate HubNet.nlogox`<br>`models/library/HubNet Activities/Unverified/Polling Advanced HubNet.nlogox` | Add the `__check-syntax` reporter, which takes a command string and reports an empty string when that string would compile. Both models fail on the next token (`word` or `expected )`) because the unknown reporter is parsed as a name. `word` itself is already implemented. |
| 4 | `ls` extension (LevelSpace) | 7 | L | 0.4 | `models/library/Code Examples/Extensions Examples/ls/Model Interactions Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/ls/Model Visualizer and Plotter Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/ls/Parent Model Example.nlogox`<br>`models/library/Curricular Models/GenEvo/GenEvo 4 Competition.nlogox`<br>`models/library/Sample Models/Biology/CRISPR/CRISPR Ecosystem LevelSpace.nlogox`<br>`models/library/Sample Models/Biology/Wolf Sheep Predation - Agent Cognition/Wolf Sheep Predation - Micro-Sims.nlogox`<br>`models/library/Sample Models/Chemistry & Physics/Kicked Rotators.nlogox` | Accept `ls:name` and run child models. A stub that only parses does not answer `ls:ask`. |
| 5 | `gis` extension | 4 | L | 0.3 | `models/library/Code Examples/Extensions Examples/gis/GIS Airport Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/gis/GIS General Examples.nlogox`<br>`models/library/Code Examples/Extensions Examples/gis/GIS Gradient Example.nlogox`<br>`models/library/IABM Textbook/chapter 8/Ticket Sales.nlogox` | Accept `gis:name` and load shapefiles, projections, and coverage into patches. |
| 6 | `time` extension | 4 | L | 0.3 | `models/library/Code Examples/Extensions Examples/time/Discrete Event Mousetrap.nlogox`<br>`models/library/Code Examples/Extensions Examples/time/Discrete Event Whack-a-Mole.nlogox`<br>`models/library/Code Examples/Extensions Examples/time/Logotimes Example.nlogox`<br>`models/library/Sample Models/Biology/Virus Using Discrete Event Simulator.nlogox` | Accept `time:name` and implement the discrete-event scheduler (`time:create`, `time:go-until`, and the anchors these models use). |
| 7 | `matrix` extension | 1 | M | 0.3 | `models/library/Code Examples/Extensions Examples/matrix/Matrix Example.nlogox` | Accept `matrix:name` and add the matrix constructors and operators this model calls. |
| 8 | `profiler` extension | 1 | M | 0.3 | `models/library/Code Examples/Extensions Examples/profiler/Profiler Example.nlogox` | Accept `profiler:name` and wrap procedure timing (`profiler:start`, `profiler:stop`, `profiler:report`). |
| 9 | `fetch` extension | 1 | M | 0.3 | `models/library/Curricular Models/CT-STEM/Calorimetry.nlogox` | Accept `fetch:name` and perform the HTTP requests this model makes, or provide a headless stub. |
| 10 | `vid` extension | 3 | L | 0.2 | `models/library/Code Examples/Extensions Examples/vid/Movie Playing Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/vid/Movie Recording Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/vid/Video Camera Example.nlogox` | Accept `vid:name` and drive movie record / playback. |
| 11 | `nw` extension | 2 | L | 0.1 | `models/library/Code Examples/Extensions Examples/nw/NW General Examples.nlogox`<br>`models/library/IABM Textbook/chapter 8/Simple Viral Marketing.nlogox` | Accept `nw:name` and add the network constructors, metrics, and layout calls these models use. |
| 12 | `py` extension | 2 | L | 0.1 | `models/library/Code Examples/Extensions Examples/py/Python Basic Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/py/Python Flocking Clusters.nlogox` | Accept `py:name` and bridge the Python calls these models make. This is an external language, not one primitive. |
| 13 | `gogo` extension | 2 | L | 0.1 | `models/library/Code Examples/Extensions Examples/gogo/GoGoMonitor.nlogox`<br>`models/library/Code Examples/Extensions Examples/gogo/GoGoMonitorSimple.nlogox` | Accept `gogo:name` and talk to a GoGo board, or fail clearly when no board is present. |
| 14 | `view2.5d` extension | 2 | L | 0.1 | `models/library/Code Examples/Extensions Examples/view2.5d/2.5d Patch View Example.nlogox`<br>`models/library/Code Examples/Extensions Examples/view2.5d/2.5d Turtle View Example.nlogox` | Accept `view2.5d:name` and render the 2.5D patch and turtle views these models open. |
| 15 | `arduino` extension | 1 | L | 0.1 | `models/library/IABM Textbook/chapter 8/Arduino Example.nlogox` | Accept `arduino:name` and talk to an Arduino, or fail clearly when no board is present. |
| 16 | `import` from `time-series` | 1 | L | 0.1 | `models/library/Sample Models/Social Science/Distribution Center Discrete Event Simulator/Distribution Center Discrete Event Simulator.nlogox` | Accept `import [names] from time-series` as a declaration and provide `ts-create`, `ts-add-row`, and `ts-write`. This model also declares `extensions [ time csv ]`, which would be the next errors. |

34 of the 37 compile failures are an unknown extension on the `extensions` line. The other three are `__check-syntax` (2) and the `import` declaration (1).

## Setup and go failures, ranked

These models compiled. The count is how many then failed the first run of `setup` or of `go`, timed out, or were skipped because of world size. Same effort weights as above.

| Rank | Group | Models | Effort | Models / hour | Examples | Fix |
| ---: | --- | ---: | --- | ---: | --- | --- |
| 1 | `sr` extension needs R | 8 | S | 8 | Diversity Example, Linear Regression Example, Wilcoxon Example | These models compile. `sr:setup` needs an R executable on PATH. The checker does not install R. |
| 2 | 4-second timeout | 5 | S | 5 | GenEvo 1 Genetic Switch, Lenia, Party | Four setups (GenEvo 1 Genetic Switch, Fur, Cyclic CA, and Lenia) and one `go` (Party) did not finish in 4 seconds. Raising `-timeout` is the change, not a missing primitive. |
| 3 | `link-length` in 2D | 3 | S | 3 | Intersecting Links Example, Dislocation Motion and Deformation, PANDA BEAR Solo | `link-length` already works in 3D. Register the same reporter for 2D links. |
| 4 | World larger than 256 | 11 | M | 2.8 | Mandelbrot (301×301), CA 1D Elementary (257×129), Voronoi (351×351) | These compile. Setup was not run because `MaxWorldSide` is 256. Raising the cap is a memory and frame-size change, not a language change. |
| 5 | Directed link breed neighbors | 2 | S | 2 | Diffusion on a Directed Network, DNA Replication Fork | Generate `out-<breed>-neighbors` (and the `in-` form) from directed link breed names. `out-link-neighbors` already exists. The first misses are `out-active-link-neighbors` and `out-cursor-drag-neighbors`. |
| 6 | `plot-x-min` | 1 | S | 1 | Walking HubNet | Add `plot-x-min`, and likely `plot-x-max`, `plot-y-min`, and `plot-y-max`. |
| 7 | `urn-with` | 1 | S | 1 | Signaling Game | Implement the `urn-with` primitive. |
| 8 | Breed `-on` given an agentset | 3 | M | 0.8 | Current in a Wire, Parallel Circuit, Series Circuit | `nuclei-on neighbors` is a breed `on` reporter handed a patch agentset. Accept an agentset the way `turtles-on` already does. |

Six more compiled models fail because the checker calls only `setup` and `go`, or a forever button such as `play`. Pac-Man and Tetris set `dead?` and `game-over?` in `new`, so `play` sees the default number 0. Urban Suite - Tijuana Bordertowns, Hex Cells Example, and 3D Solids call `tick` without `reset-ticks` in the `setup` procedure. Boxplot Example has no `setup` and then fails in `go` because `sr:setup` was not called. These are not missing primitives.

Nine more compiled models fail in `setup` or `go` for reasons that do not group: `remove-item` index out of range (DNA Protein Synthesis), no agent for `myself` (Current in a Wire HubNet), a `range` step of `0.01` treated as zero (SmoothLife), end of file on a read (Artificial Anasazi), no open file (File Output Example), `read-from-string` on an empty string (User Interaction Example), `empty?` given something other than a list or string (Oil Cartel Alternate HubNet), `expected a reporter` after `__includes` (Wolf Sheep Predation - Micro-Sims Cognitive Model), and `of` expected an agent or agentset (Taxi Cabs).

## Per-model results

`Compile` is the gate above. `Setup` and `Go` are `ok`, `error`, `skipped` (compiled, but not run), `timeout`, or `absent`. On a compile failure, `absent` means the code tab itself did not compile, so procedures were not recorded. `Go` shows the number of successful ticks when that run finished, including a `go` that stopped itself before the tick budget. The error is the first one.

| Model | Compile | Setup | Go | First error |
| --- | --- | --- | --- | --- |
| `library/3D/Code Examples/Airplane Landing Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Bouncing Balls Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Hill Climbing Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Neighborhoods Example 3D.nlogox3d` | ok | ok | absent |  |
| `library/3D/Code Examples/Network Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Shapes Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Spherical Path Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Three Loops Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Trails Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Turtle Dance Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Turtle Perspective Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Turtle and Observer Motion Example 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Code Examples/Uniform Distribution on a Sphere Example 3D.nlogox3d` | ok | ok | absent |  |
| `library/3D/Sample Models/DLA 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Fireworks 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Flocking 3D Alternate.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Flocking 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Follower 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/GasLab/GasLab Free Gas 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/GasLab/GasLab Single Collision 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/GasLab/GasLab Two Gas 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Hydrogen Diffusion 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Life 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Maze 3D.nlogox3d` | ok | ok | absent |  |
| `library/3D/Sample Models/Mousetraps 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Percolation 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Preferential Attachment 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Raindrops 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Rope 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Sand 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Sandpile 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Sierpinski Simple 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Sunflower 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Surface Walking 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Termites 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Tree Simple 3D.nlogox3d` | ok | ok | 3 |  |
| `library/3D/Sample Models/Wave Machine 3D.nlogox3d` | ok | ok | 3 |  |
| `library/Alternative Visualizations/Ethnocentrism - Alternative Visualization.nlogox` | ok | ok | 3 |  |
| `library/Alternative Visualizations/Flocking - Alternative Visualizations.nlogox` | ok | ok | 3 |  |
| `library/Alternative Visualizations/Heat Diffusion - Alternative Visualization.nlogox` | ok | ok | 3 |  |
| `library/Alternative Visualizations/Virus - Alternative Visualization.nlogox` | ok | ok | 3 |  |
| `library/Alternative Visualizations/Virus - Circle Visualization.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/3D Shapes Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Ask Ordering Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Ask-Concurrent Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Bounce Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Box Drawing Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Breed Procedures Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Breeds and Shapes Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Case Conversion Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Circular Path Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Color Chart Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Communication-T-P Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Communication-T-T Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Diffuse Off Edges Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/csv/CSV Example.nlogox` | fail | absent | absent | line 2: unknown extension csv |
| `library/Code Examples/Extensions Examples/gis/GIS Airport Example.nlogox` | fail | absent | absent | line 2: unknown extension gis |
| `library/Code Examples/Extensions Examples/gis/GIS General Examples.nlogox` | fail | absent | absent | line 2: unknown extension gis |
| `library/Code Examples/Extensions Examples/gis/GIS Gradient Example.nlogox` | fail | absent | absent | line 2: unknown extension gis |
| `library/Code Examples/Extensions Examples/gogo/GoGoMonitor.nlogox` | fail | absent | absent | line 2: unknown extension gogo |
| `library/Code Examples/Extensions Examples/gogo/GoGoMonitorSimple.nlogox` | fail | absent | absent | line 2: unknown extension gogo |
| `library/Code Examples/Extensions Examples/ls/Model Interactions Example.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Code Examples/Extensions Examples/ls/Model Visualizer and Plotter Example.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Code Examples/Extensions Examples/ls/Parent Model Example.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Code Examples/Extensions Examples/matrix/Matrix Example.nlogox` | fail | absent | absent | line 2: unknown extension matrix |
| `library/Code Examples/Extensions Examples/nw/NW General Examples.nlogox` | fail | absent | absent | line 2: unknown extension nw |
| `library/Code Examples/Extensions Examples/palette/Color Bubbles.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/palette/Color Painting.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/palette/Color Reveal.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/palette/Palette Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/profiler/Profiler Example.nlogox` | fail | absent | absent | line 2: unknown extension profiler |
| `library/Code Examples/Extensions Examples/py/Python Basic Example.nlogox` | fail | absent | absent | line 2: unknown extension py |
| `library/Code Examples/Extensions Examples/py/Python Flocking Clusters.nlogox` | fail | absent | absent | line 2: unknown extension py |
| `library/Code Examples/Extensions Examples/rnd/Rnd Example.nlogox` | fail | absent | absent | line 2: unknown extension rnd |
| `library/Code Examples/Extensions Examples/sound/Beatbox.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/sound/Composer.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/sound/GasLab With Sound.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Extensions Examples/sound/Musical Phrase Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sound/Percussion Workbench.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sound/Sound Workbench.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sr/Boxplot Example.nlogox` | ok | absent | error | line 83: sr:setup must be called before using other sr primitives |
| `library/Code Examples/Extensions Examples/sr/DataFile Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sr/Diversity Example.nlogox` | ok | error | skipped | line 52: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Example 1.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sr/Interactive Shell.nlogox` | ok | error | skipped | line 23: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Linear Regression Example.nlogox` | ok | error | skipped | line 30: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Package Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sr/Patches to R Matrix.nlogox` | ok | error | skipped | line 22: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Plot Example 1.nlogox` | ok | error | skipped | line 22: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Plot to File Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sr/Plotting.nlogox` | ok | skipped | skipped | world is 501x81, GoNetLogo allows at most 256 patches on a side |
| `library/Code Examples/Extensions Examples/sr/RScript Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/sr/Ripleys-K Example.nlogox` | ok | error | skipped | line 36: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Spearman Example.nlogox` | ok | error | skipped | line 24: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/sr/Wilcoxon Example.nlogox` | ok | error | skipped | line 28: sr:setup could not find R; install R and put the R executable on PATH |
| `library/Code Examples/Extensions Examples/table/Table Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Extensions Examples/time/Discrete Event Mousetrap.nlogox` | fail | absent | absent | line 2: unknown extension time |
| `library/Code Examples/Extensions Examples/time/Discrete Event Whack-a-Mole.nlogox` | fail | absent | absent | line 2: unknown extension time |
| `library/Code Examples/Extensions Examples/time/Logotimes Example.nlogox` | fail | absent | absent | line 2: unknown extension time |
| `library/Code Examples/Extensions Examples/vid/Movie Playing Example.nlogox` | fail | absent | absent | line 2: unknown extension vid |
| `library/Code Examples/Extensions Examples/vid/Movie Recording Example.nlogox` | fail | absent | absent | line 2: unknown extension vid |
| `library/Code Examples/Extensions Examples/vid/Video Camera Example.nlogox` | fail | absent | absent | line 2: unknown extension vid |
| `library/Code Examples/Extensions Examples/view2.5d/2.5d Patch View Example.nlogox` | fail | absent | absent | line 2: unknown extension view2.5d |
| `library/Code Examples/Extensions Examples/view2.5d/2.5d Turtle View Example.nlogox` | fail | absent | absent | line 2: unknown extension view2.5d |
| `library/Code Examples/File Input Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/File Output Example.nlogox` | ok | ok | error | line 41: line 45: no open file |
| `library/Code Examples/Fully Connected Network Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Grouping Turtles Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/HSB and RGB Example.nlogox` | ok | absent | 3 |  |
| `library/Code Examples/Halo Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Hatch Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Hex Cells Example.nlogox` | ok | absent | error | line 53: the tick counter has not been started yet. Use RESET-TICKS |
| `library/Code Examples/Hex Turtles Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Hill Climbing Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Histogram Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Image Import Example.nlogox` | ok | absent | absent | world is 401x401, GoNetLogo allows at most 256 patches on a side |
| `library/Code Examples/Image Resource Example.nlogox` | ok | absent | absent | world is 401x401, GoNetLogo allows at most 256 patches on a side |
| `library/Code Examples/Info Tab Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Intersecting Lines Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Intersecting Links Example.nlogox` | ok | error | skipped | line 20: line 37: line 93: line 99: line 99: nothing named LINK-LENGTH has been defined |
| `library/Code Examples/Label Position Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Lattice-Walking Turtles Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Line of Sight Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Link Breeds Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Link Lattice Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Link-Walking Turtles Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Look Ahead Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Lottery Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Many Regions Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Mobile Aggregation Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Moore & Von Neumann Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Mouse Drag Multiple Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Mouse Drag One Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Mouse Example.nlogox` | ok | absent | 3 |  |
| `library/Code Examples/Mouse Recording Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Move Towards Target Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Myself Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Neighborhoods Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Network Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Network Import Example.nlogox` | ok | absent | absent |  |
| `library/Code Examples/Next Patch Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/One Turtle Per Patch Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Ordered Agent Drawing Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Partners Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Patch Clusters Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Patch Coordinates Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Patch Outlines Example.nlogox` | ok | absent | 3 |  |
| `library/Code Examples/Perspective Demos/Ants (Perspective Demo).nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Perspective Demos/Flocking (Perspective Demo).nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Perspective Demos/GasLab Gas in a Box (Perspective Demo).nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Perspective Demos/Termites (Perspective Demo).nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Perspective Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Plot Axis Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Plot Smoothing Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Plotting Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Random Grid Walk Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Random Network Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Random Seed Example.nlogox` | ok | absent | 3 |  |
| `library/Code Examples/Random Walk Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Rolling Plot Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Scale-color Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Scatter Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Shape Animation Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/State Machine Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Tie System Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Transparency Example.nlogox` | ok | ok | absent |  |
| `library/Code Examples/Tutorial 3.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/User Interaction Example.nlogox` | ok | absent | error | line 10: read-from-string could not read "" |
| `library/Code Examples/Vision Cone Example.nlogox` | ok | ok | 3 |  |
| `library/Code Examples/Wall Following Example.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Bird Breeder.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Bug Hunt Coevolution.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Bug Hunt Consumers.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Bug Hunt Drift.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Bug Hunt Predators and Invasive Species.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/DNA Protein Synthesis.nlogox` | ok | error | skipped | line 174: line 187: line 273: remove-item index out of range |
| `library/Curricular Models/BEAGLE Evolution/DNA Replication Fork.nlogox` | ok | ok | error | line 329: line 649: line 689: line 689: nothing named OUT-CURSOR-DRAG-NEIGHBORS has been defined |
| `library/Curricular Models/BEAGLE Evolution/EACH/Altruism.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/EACH/Cooperation.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/EACH/Divide The Cake.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Fish Tank Genetic Drift.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Bird Breeders HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Bug Hunters Adaptations HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Bug Hunters Camouflage HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Bug Hunters Competition HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Critter Designers HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Fish Spotters HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/HubNet Activities/Guppy Spots HubNet.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Plant Hybridization.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Plant Speciation.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/BEAGLE Evolution/Red Queen.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/1D Motion Maps.nlogox` | ok | skipped | skipped | world is 401x101, GoNetLogo allows at most 256 patches on a side |
| `library/Curricular Models/CT-STEM/Calorimetry.nlogox` | fail | absent | absent | line 2: unknown extension fetch |
| `library/Curricular Models/CT-STEM/Free Fall.nlogox` | ok | skipped | absent | world is 41x341, GoNetLogo allows at most 256 patches on a side |
| `library/Curricular Models/CT-STEM/Habitat Preference Behavior.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/Hardy Weinberg Equilibrium.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/Kidney Reabsorption.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/Mendelian Inheritance.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/Natural Selection - Camouflage.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/Pendulum.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/CT-STEM/Volume Temperature.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 1 Bike Tire.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 2 Changing Pressure.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 3 Circular Particles.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 4 Number and Pressure.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 5 Temperature and Pressure.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 6 Volume and Pressure.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 7 Ideal Gas Law.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry 8 Gas Particle Sandbox.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry Atmosphere.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry Gas Combustion.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry Reversible Reaction.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry Rusting Reaction.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Connected Chemistry/Connected Chemistry Solid Combustion.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/GenEvo/GenEvo 1 Genetic Switch.nlogox` | ok | timeout | skipped | timed out after 4s |
| `library/Curricular Models/GenEvo/GenEvo 2 Genetic Drift.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/GenEvo/GenEvo 3 Genetic Drift and Natural Selection.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/GenEvo/GenEvo 4 Competition.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Curricular Models/GenEvo/Synthetic Biology - Genetic Switch.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Lattice Land/Lattice Land - Explore.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Lattice Land/Lattice Land - Triangles Dissection.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Lattice Land/Lattice Land - Triangles Explore.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/MaterialSim/MaterialSim Grain Growth.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Mind the Gap/MTG 1 Equal Opportunities HubNet.nlogox` | ok | ok | 1 |  |
| `library/Curricular Models/Mind the Gap/MTG 2 Random Assignment HubNet.nlogox` | ok | ok | 1 |  |
| `library/Curricular Models/Mind the Gap/MTG 3 Feedback Loop HubNet.nlogox` | ok | ok | 1 |  |
| `library/Curricular Models/ModelSim/Evolution/Bacteria Food Hunt.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ModelSim/Evolution/Bacteria Hunt Speeds.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ModelSim/Population Biology/Bug Hunt Disruptions.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ModelSim/Population Biology/Bug Hunt Environmental Changes.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ModelSim/Population Biology/Bug Hunt Predators and Invasive Species - Two Regions.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/NIELS/Current in a Wire HubNet.nlogox` | ok | error | skipped | line 53: line 152: line 455: line 455: there is no agent for MYSELF to refer to |
| `library/Curricular Models/NIELS/Current in a Wire.nlogox` | ok | ok | error | line 92: line 104: expected an agent |
| `library/Curricular Models/NIELS/Electron Sink.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/NIELS/Electrostatics.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/NIELS/Parallel Circuit.nlogox` | ok | ok | error | line 96: line 129: expected an agent |
| `library/Curricular Models/NIELS/Series Circuit.nlogox` | ok | ok | error | line 106: line 119: expected an agent |
| `library/Curricular Models/PNoM/PNoM 1 Diffusion Sandbox.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/PNoM/PNoM 2 Diffusion Sensor Sandbox.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/PNoM/PNoM 3 Virtual Syringe.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/PNoM/PNoM 4 Virtual Syringe Force Graph.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/PNoM/PNoM 5 Virtual Syringe Temperature Graph.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/PNoM/PNoM 6 Particle Sandbox Gravity.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/PNoM/PNoM 7 Particle Sandbox Intermolecular Forces.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ProbLab/4 Block Stalagmites.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ProbLab/4 Block Two Stalagmites.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ProbLab/4 Blocks.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ProbLab/Histo Blocks.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/ProbLab/Sampler Solo.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Awareness.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Cells.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Economic Disparity.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Path Dependence.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Pollution.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Positive Feedback.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Recycling.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Sprawl Effect.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Structure from Randomness 1.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Structure from Randomness 2.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/Urban Suite/Urban Suite - Tijuana Bordertowns.nlogox` | ok | error | skipped | line 29: the tick counter has not been started yet. Use RESET-TICKS |
| `library/Curricular Models/epiDEM/epiDEM Basic.nlogox` | ok | ok | 3 |  |
| `library/Curricular Models/epiDEM/epiDEM Travel and Control.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/BeeSmart HubNet.nlogox` | fail | absent | absent | line 2: unknown extension csv |
| `library/HubNet Activities/Code Examples/Client Overrides Example HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Code Examples/Client Perspective Example HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Code Examples/Template HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Dice Stalagmite HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Disease Doctors HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Disease HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Gridlock HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Memory HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Minority Game HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Polling HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Root Beer Game HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Sampler HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Tragedy of the Commons HubNet.nlogox` | ok | ok | 1 |  |
| `library/HubNet Activities/Unverified/Function HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Unverified/Gridlock Alternate HubNet.nlogox` | fail | absent | absent | line 433: nothing named WORD has been defined |
| `library/HubNet Activities/Unverified/Investments HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Unverified/Oil Cartel Alternate HubNet.nlogox` | ok | absent | error | line 112: line 338: empty? expected a list or string |
| `library/HubNet Activities/Unverified/PANDA BEAR HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Unverified/Polling Advanced HubNet.nlogox` | fail | absent | absent | line 1134: expected ) |
| `library/HubNet Activities/Unverified/Predator Prey Game HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Unverified/Prisoners Dilemma HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Unverified/Public Good HubNet.nlogox` | ok | ok | 3 |  |
| `library/HubNet Activities/Unverified/Restaurants HubNet.nlogox` | ok | ok | 1 |  |
| `library/HubNet Activities/Unverified/Walking HubNet.nlogox` | ok | error | skipped | line 68: line 426: line 398: line 398: nothing named PLOT-X-MIN has been defined |
| `library/IABM Textbook/chapter 0/Turtles Circling Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 1/Ants Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 2/Heroes and Cowards.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 2/Life Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 2/Simple Economy.nlogox` | ok | skipped | skipped | world is 501x81, GoNetLogo allows at most 256 patches on a side |
| `library/IABM Textbook/chapter 3/DLA Extensions/DLA Simple Extension 1.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/DLA Extensions/DLA Simple Extension 2.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/DLA Extensions/DLA Simple Extension 3.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/DLA Extensions/DLA Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/El Farol Extensions/El Farol Extension 1.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/El Farol Extensions/El Farol Extension 2.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/El Farol Extensions/El Farol Extension 3.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/El Farol Extensions/El Farol.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Fire Extensions/Fire Simple Extension 1.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Fire Extensions/Fire Simple Extension 2.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Fire Extensions/Fire Simple Extension 3.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Fire Extensions/Fire Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Segregation Extensions/Segregation Simple Extension 1.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Segregation Extensions/Segregation Simple Extension 2.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Segregation Extensions/Segregation Simple Extension 3.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 3/Segregation Extensions/Segregation Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 4/Wolf Sheep Simple 1.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 4/Wolf Sheep Simple 2.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 4/Wolf Sheep Simple 3.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 4/Wolf Sheep Simple 4.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 4/Wolf Sheep Simple 5.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Agentset Efficiency.nlogox` | ok | ok | absent |  |
| `library/IABM Textbook/chapter 5/Agentset Ordering.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Communication-T-T Network Example.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Preferential Attachment Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Random Network.nlogox` | ok | ok | absent |  |
| `library/IABM Textbook/chapter 5/Traffic Basic Adaptive Individuals.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Traffic Basic Adaptive.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Traffic Basic Utility.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 5/Traffic Grid Goal.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 6/Spread of Disease.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 7/Voting Component Verification.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 7/Voting Sensitivity Analysis.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Arduino Example.nlogox` | fail | absent | absent | line 2: unknown extension arduino |
| `library/IABM Textbook/chapter 8/Disease With Android Avoidance HubNet.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Example HubNet.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Run Example.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Run Result Example.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Sandpile Simple.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Simple Machine Learning.nlogox` | ok | ok | 3 |  |
| `library/IABM Textbook/chapter 8/Simple Viral Marketing.nlogox` | fail | absent | absent | line 2: unknown extension nw |
| `library/IABM Textbook/chapter 8/Ticket Sales.nlogox` | fail | absent | absent | line 2: unknown extension gis |
| `library/Sample Models/Art/Diffusion Graphics.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Art/Fireworks.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Art/Follower.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Art/GenJam - Duple.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Art/Geometron Top-Down.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Art/Kaleidoscope.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Art/Optical Illusions.nlogox` | ok | absent | absent |  |
| `library/Sample Models/Art/Sound Machines.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Ant Lines.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Ants.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Autumn.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/BeeSmart Hive Finding.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Blood Sugar Regulation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/CRISPR/CRISPR Bacterium LevelSpace.nlogox` | ok | ok | 1 |  |
| `library/Sample Models/Biology/CRISPR/CRISPR Bacterium.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/CRISPR/CRISPR Ecosystem LevelSpace.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Sample Models/Biology/CRISPR/CRISPR Ecosystem.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Chloroplasts and Food.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Daisyworld.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Disease Solo.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Anisogamy.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Bacterial Infection.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Baldwin Effect.nlogox` | fail | absent | absent | line 2: unknown extension rnd |
| `library/Sample Models/Biology/Evolution/Bug Hunt Camouflage.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Bug Hunt Speeds.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Echo.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Genetic Drift/GenDrift P global.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Genetic Drift/GenDrift P local.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Genetic Drift/GenDrift T interact.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Genetic Drift/GenDrift T reproduce.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Mammoths.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Mimicry.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Peppered Moths.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Sex Ratio Equilibrium.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Sunflower Biomorphs.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Vision Evolution.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Evolution/Wolf Sheep Stride Inheritance.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Fairy Circles.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Fireflies.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Flocking Vee Formations.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Flocking.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Food Reward Learning.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Fur.nlogox` | ok | timeout | skipped | timed out after 4s |
| `library/Sample Models/Biology/HIV.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Heatbugs.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Honeycomb.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Invasive Plants.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Membrane Formation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Moths.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Muscle Development.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Rabbits Grass Weeds.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Repressilator 1D.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Rock Paper Scissors.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Shepherds.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Simple Birth Rates.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Slime Mold Network.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Slime.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Sunflower Emergent.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Sunflower.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Termites.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Tumor.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Unverified/Algae.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Unverified/Plant Growth.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Virus Using Discrete Event Simulator.nlogox` | fail | absent | absent | line 2: unknown extension time |
| `library/Sample Models/Biology/Virus.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Biology/Wolf Sheep Predation - Agent Cognition/Wolf Sheep Predation - Micro-Sims Cognitive Model.nlogox` | ok | ok | error | line 1: expected a reporter |
| `library/Sample Models/Biology/Wolf Sheep Predation - Agent Cognition/Wolf Sheep Predation - Micro-Sims.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Sample Models/Biology/Wolf Sheep Predation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Boiling.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chaos in a Box.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Acids and Bases/Buffer.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Acids and Bases/Strong Acid.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Acids and Bases/Unverified/Diprotic Acid.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Acids and Bases/Weak Acid.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/B-Z Reaction.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Chemical Equilibrium.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Enzyme Kinetics.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Radical Polymerization.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Simple Kinetics 1.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Simple Kinetics 2.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Chemical Reactions/Simple Kinetics 3.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Diffusion Limited Aggregation/DLA Alternate Linear.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Diffusion Limited Aggregation/DLA Alternate.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Diffusion Limited Aggregation/DLA.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Gas Chromatography.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Adiabatic Piston.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Atmosphere.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Circular Particles.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Free Gas.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Gas in a Box.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Gravity Box.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Isothermal Piston.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Maxwells Demon.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Single Collision.nlogox` | ok | ok | 1 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/GasLab Two Gas.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/Unverified/GasLab Heat Box.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/Unverified/GasLab Moving Piston.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/Unverified/GasLab Pressure Box.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/GasLab/Unverified/GasLab Second Law.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Hydrogen Gas Production.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Ising.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Kicked Rotator.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Kicked Rotators.nlogox` | fail | absent | absent | line 2: unknown extension ls |
| `library/Sample Models/Chemistry & Physics/Materials Science/Crystallization/Crystallization Basic.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Crystallization/Crystallization Directed.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Crystallization/Crystallization Moving.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Current in a Semiconductor.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Dislocation Motion and Deformation.nlogox` | ok | error | skipped | line 56: line 160: line 491: line 491: nothing named LINK-LENGTH has been defined |
| `library/Sample Models/Chemistry & Physics/Materials Science/Heat Diffusion.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Interstitial Diffusion.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Molecular Dynamics Lennard-Jones.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Monte Carlo Lennard-Jones.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Polymer Dynamics.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Radical Polymerization with Chains.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Materials Science/Solid Diffusion.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Mechanics/Random Balls.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Mechanics/Unverified/Gravitation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Mechanics/Unverified/N-Bodies.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Radioactivity/Decay.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Radioactivity/Unverified/Reactor Top Down.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Radioactivity/Unverified/Reactor X-Section.nlogox` | ok | ok | 1 |  |
| `library/Sample Models/Chemistry & Physics/Sand.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Sandpile.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Thermostat.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Turbulence.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Unverified/Osmotic Pressure.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Unverified/Scattering.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Chladni Figures.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Lattice Gas Automaton.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Rope.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Unverified/Doppler.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Unverified/Raindrops.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Unverified/Speakers.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Chemistry & Physics/Waves/Wave Machine.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Artificial Neural Net - Multilayer.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Artificial Neural Net - Perceptron.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/Brian's Brain.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Elementary.nlogox` | ok | skipped | skipped | world is 257x129, GoNetLogo allows at most 256 patches on a side |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D General.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Simple Examples/CA 1D Rule 110.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Simple Examples/CA 1D Rule 250.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Simple Examples/CA 1D Rule 30 Turtle.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Simple Examples/CA 1D Rule 30.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Simple Examples/CA 1D Rule 90.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D Totalistic.nlogox` | ok | skipped | skipped | world is 257x129, GoNetLogo allows at most 256 patches on a side |
| `library/Sample Models/Computer Science/Cellular Automata/CA 1D-Squaring.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA Continuous.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/CA Stochastic.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/Cyclic CA.nlogox` | ok | timeout | skipped | timed out after 4s |
| `library/Sample Models/Computer Science/Cellular Automata/Lenia.nlogox` | ok | timeout | skipped | timed out after 4s |
| `library/Sample Models/Computer Science/Cellular Automata/Life Turtle-Based.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Cellular Automata/Life.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Dining Philosophers.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Hex Cell Aggregation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/K-Means Clustering.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/PageRank.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Painted Desert Challenge.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Particle Swarm Optimization.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Particle Systems/Particle System Basic.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Particle Systems/Particle System Flame.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Particle Systems/Particle System Fountain.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Particle Systems/Particle System Waterfall.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Robby the Robot.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Robotic Factory.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Simple Genetic Algorithm.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/SmoothLife.nlogox` | ok | error | skipped | line 15: line 100: range step cannot be zero |
| `library/Sample Models/Computer Science/Turing Machine 2D.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Unverified/Merge Sort.nlogox` | ok | ok | absent |  |
| `library/Sample Models/Computer Science/Unverified/Simulated Annealing.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Vants.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Computer Science/Wandering Letters.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/Climate Change.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/Continental Divide.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/Erosion.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/Fire.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/Grand Canyon.nlogox` | ok | skipped | skipped | world is 301x301, GoNetLogo allows at most 256 patches on a side |
| `library/Sample Models/Earth Science/Percolation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/River Meanders.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Earth Science/Unverified/Lightning.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Games/Ant Adaptation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Games/Frogger.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Games/Lunar Lander.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Games/Minesweeper.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Games/Pac-Man.nlogox` | ok | absent | error | line 76: expected a true/false value, got a number |
| `library/Sample Models/Games/Planarity.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Games/Tetris.nlogox` | ok | absent | error | line 130: expected a true/false value, got a number |
| `library/Sample Models/Games/Unverified/Pac-Man Level Editor.nlogox` | ok | absent | 3 |  |
| `library/Sample Models/Games/Unverified/Projectile Attack.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/3D Solids.nlogox` | ok | ok | error | line 173: the tick counter has not been started yet. Use RESET-TICKS |
| `library/Sample Models/Mathematics/3D Surface.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Color Fractions.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Conic Sections/Emergent Shapes - Ellipse.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Conic Sections/Emergent Shapes - Hyperbola.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Conic Sections/Emergent Shapes - Parabola.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Division.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Fractals/Koch Curve.nlogox` | ok | ok | absent |  |
| `library/Sample Models/Mathematics/Fractals/L-System Fractals.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Fractals/Mandelbrot.nlogox` | ok | skipped | skipped | world is 301x301, GoNetLogo allows at most 256 patches on a side |
| `library/Sample Models/Mathematics/Fractals/Sierpinski Simple.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Fractals/Star Fractal.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Fractals/Tree Simple.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Mousetraps.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/Binomial Rabbits.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/Birthdays.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/Galton Box.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Dice Stalagmite.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Dice.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Prob Graphs Basic.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/ProbLab Genetics.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Random Basic.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Stochastic Patchwork.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/9-Blocks.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Central Limit Theorem.nlogox` | ok | ok | 1 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Equidistant Probability.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Expected Value Advanced.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Expected Value.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Partition Permutation Distribution.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Random Basic Advanced.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Random Combinations and Permutations.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Sample Stalagmite.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/ProbLab/Unverified/Shuffle Board.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/Random Walk 360.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/Three Doors.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Probability/Unverified/Random Walk Left Right.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Pursuit.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Rugby.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Turtles Circling.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Unverified/PANDA BEAR Solo.nlogox` | ok | error | skipped | line 39: line 112: line 112: nothing named LINK-LENGTH has been defined |
| `library/Sample Models/Mathematics/Unverified/Surface Walking 2D.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Vector Fields.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Voronoi - Emergent.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Mathematics/Voronoi.nlogox` | ok | skipped | skipped | world is 351x351, GoNetLogo allows at most 256 patches on a side |
| `library/Sample Models/Networks/Diffusion on a Directed Network.nlogox` | ok | ok | error | line 61: line 61: nothing named OUT-ACTIVE-LINK-NEIGHBORS has been defined |
| `library/Sample Models/Networks/Giant Component.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Networks/Preferential Attachment.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Networks/Small Worlds.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Networks/Team Assembly.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Networks/Virus on a Network.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Philosophy/Signaling Game.nlogox` | ok | ok | error | line 68: primitive urn-with is not implemented yet |
| `library/Sample Models/Psychology/Piaget-Vygotsky Game.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Consumer Choice.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Distribution Center Discrete Event Simulator/Distribution Center Discrete Event Simulator.nlogox` | fail | absent | absent | line 2: expected a declaration or procedure, got import |
| `library/Sample Models/Social Science/Economics/Bidding Market.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Braess Paradox.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Fruit Wars.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Hotelling's Law.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Limited Order Book.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Oil Cartel HubNet.nlogox` | ok | absent | 1 |  |
| `library/Sample Models/Social Science/Economics/Sugarscape/Sugarscape 1 Immediate Growback.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Sugarscape/Sugarscape 2 Constant Growback.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Sugarscape/Sugarscape 3 Wealth Distribution.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Unverified/Bank Reserves.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Unverified/Cash Flow.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Economics/Wealth Distribution.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Ethnocentrism.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Hockey.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Language Change.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Minority Game.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Party.nlogox` | ok | ok | timeout | timed out after 4s |
| `library/Sample Models/Social Science/Paths.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Prisoner's Dilemma/Prisoner's Dilemma Basic Evolutionary.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Prisoner's Dilemma/Prisoner's Dilemma Basic.nlogox` | ok | ok | absent |  |
| `library/Sample Models/Social Science/Prisoner's Dilemma/Prisoner's Dilemma N-Person Iterated.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Prisoner's Dilemma/Prisoner's Dilemma Two Person Iterated.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Rebellion.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Rumor Mill.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Scatter.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Segregation.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Taxi Cabs.nlogox` | ok | ok | error | line 114: line 628: line 622: line 581: of expected an agent or agentset |
| `library/Sample Models/Social Science/Traffic 2 Lanes.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Traffic Basic.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Traffic Grid.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Unverified/Artificial Anasazi.nlogox` | ok | error | skipped | line 98: line 350: end of file reached |
| `library/Sample Models/Social Science/Unverified/Traffic Intersection.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/Social Science/Voting.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/System Dynamics/Exponential Growth.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/System Dynamics/Logistic Growth.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/System Dynamics/Unverified/Tabonuco Yagrumo Hybrid.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/System Dynamics/Unverified/Tabonuco Yagrumo.nlogox` | ok | ok | 3 |  |
| `library/Sample Models/System Dynamics/Wolf Sheep Predation (Docked Hybrid).nlogox` | ok | ok | 3 |  |
| `library/Sample Models/System Dynamics/Wolf Sheep Predation (System Dynamics).nlogox` | ok | ok | 3 |  |
| `Robby the Robot.nlogo` | ok | ok | 3 |  |

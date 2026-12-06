# Example models

These `.nlogo` files are the programs GoNetLogo embeds. The server reads model files only from this directory (`MODELS_DIR` overrides it; otherwise the directory is discovered from the working directory or the executable). `library/` and `gnl/` are not embedded. The server and the Docker image read them from this directory.

| File | Origin |
| --- | --- |
| `fire.nlogo` | Original forest-fire demo. Inspired by Wilensky's Fire model; this source is not that file. |
| `life.nlogo` | Original Conway's Game of Life demo. |
| `output.nlogo` | Original output-widget demo. |
| `termites.nlogo` | Original termites demo. Inspired by the Resnick termites model; this source is an original write-up of that rule. |
| `wolfsheep.nlogo` | Original wolf-sheep demo. |
| `edge.nlogo` | Original non-wrapping world. Eight turtles walk until `fd` stops them on the last patch inside the edge. |
| `plot.nlogo` | Original plot demo. One plot follows turtle counts; another draws a fixed-range wave. |
| `Robby the Robot.nlogo` | Unmodified NetLogo Models Library sample. See the credit and license below. |
| `library/` | Unmodified snapshot of the NetLogo Models Library, commit `bf0626a89358b48494066862843a91f36f2556cf` (2026-10-20) of https://github.com/NetLogo/models. `library/README.md` is that repository's readme. `library.sha256` is the checksum of every file under `library/`. |
| `gnl/` | GoNetLogo models. Each file sits directly in this folder, with any companion file beside it. |

`Robby the Robot.nlogo` stays in this directory so anything that opens `models/Robby the Robot.nlogo` keeps working. The same model in the library snapshot is `library/Sample Models/Computer Science/Robby the Robot.nlogox`.

The snapshot leaves out preview images, the upstream `test/` tree, Scala sources, and build files. No companion file larger than 2 MiB was copied. Counts at that commit: 578 `.nlogox` models, 37 `.nlogox3d` models, 1 `.nls` include, 2 `.nlm` files, and 84 small companion files. This snapshot of `main` has no `.nlogo` files.

GoNetLogo models live under `gnl/` so `library/` can stay byte-for-byte upstream:

| Path | What it is |
| --- | --- |
| `gnl/Beatbox.nlogox` | Stock Beatbox plus the funk1, reggae1, bossa1, boombap1, shuffle1, and disco1 beats, stored in the file as resources. |
| `gnl/Pianoroll.nlogox` | Falling-note MIDI player. Setup fills the folder menu from `assets/midi/manifest.json`. It is a GoNetLogo model, not part of the upstream library. |
| `gnl/PianorollV2.nlogox` | The same player with audio-clock scheduling, a longer lookahead, delayed drums, soundfont preload, reverb, and a pedal strip on the right of the roll. |
| `gnl/Bitmap Example.nlogox` | Bitmap extension example. `swatch.png` sits beside it. |
| `gnl/Kelly Criterion.nlogox` | Kelly betting model. |

## Robby the Robot

`Robby the Robot.nlogo` is the classic text model from the NetLogo Models Library, tag `6.4.0`, path `Sample Models/Computer Science/Robby the Robot.nlogo`. The model's version line is NetLogo 6.3.0. The current Models Library `main` branch ships this model as `.nlogox`; this copy is the `.nlogo` file from the 6.x tag, byte for byte.

The Info tab states the following.

### Credits and references

Robby was invented by Melanie Mitchell and described in her book _Complexity: A Guided Tour_ (Oxford University Press, 2009), pages 130-142. Robby was inspired by The "Herbert" robot developed at the MIT Artificial Intelligence Lab in the 1980s.

This NetLogo version of Robby is based on Mitchell's earlier versions in NetLogo and C. It uses code from the Simple Genetic Algorithms model (Stonedahl & Wilensky, 2008) in the NetLogo Sample Models Library.

Robby resembles a simpler version of Richard E. Pattis' Karel the Robot, https://en.wikipedia.org/wiki/Karel_(programming_language).

### How to cite

If you mention this model or the NetLogo software in a publication, we ask that you include the citations below.

For the model itself:

* Mitchell, M., Tisue, S. and Wilensky, U. (2012).  NetLogo Robby the Robot model.  http://ccl.northwestern.edu/netlogo/models/RobbytheRobot.  Center for Connected Learning and Computer-Based Modeling, Northwestern University, Evanston, IL.

Please cite the NetLogo software as:

* Wilensky, U. (1999). NetLogo. http://ccl.northwestern.edu/netlogo/. Center for Connected Learning and Computer-Based Modeling, Northwestern University, Evanston, IL.

### Copyright and license

The Info tab marks the model CC0 and states:

Public Domain: To the extent possible under law, Uri Wilensky has waived all copyright and related or neighboring rights to this model.

The code section repeats that waiver:

```
; Public Domain:
; To the extent possible under law, Uri Wilensky has waived all
; copyright and related or neighboring rights to this model.
```

CC0 1.0 Universal: https://creativecommons.org/publicdomain/zero/1.0/

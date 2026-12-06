# Third-party material

## Fluid Release 3 General MIDI SoundFont

The web UI's instrument samples are derived from FluidR3_GM.sf2, Release 3 of
Frank Wen's Fluid soundfont.

- Copyright (c) 2000-2002, 2008 Frank Wen <getfrank@gmail.com>
- Copyright (c) 2008 Toby Smithe
- License: MIT
- Source package: Debian `fluid-soundfont-gm` 3.1-6
- SHA-256 of `FluidR3_GM.sf2`: `74594e8f4250680adf590507a306655a299935343583256f3b722c48a1bc1cb0`

GoNetLogo keeps one General MIDI program per file, plus the Standard drum kit.
Stereo pairs use the left channel. The velocity layer that contains velocity
100 is kept. Each zone is mono MP3. Loop points and key ranges follow the
soundfont, and a note between sampled keys is pitch-shifted from the recorded
root. `frontend/scripts/extract-soundfont.py` regenerates the files.
`scripts/upload-soundfont.sh` uploads them.

The bytes are not in this repository. They are hosted at
<https://app.sapienexmachina.si/assets/soundfont/v1/>
(same file names: `0.gms` through `127.gms`, `drums.gms`, and `NOTICE`).
The browser loads a file the first time a model plays that instrument.
`VITE_SOUNDFONT_BASE` overrides that URL.

Frank Wen released Fluid under the MIT license:

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## Pianoroll MIDI library

The Pianoroll and PianorollV2 models play MIDI files hosted on the landing CDN at
<https://app.sapienexmachina.si/assets/midi/>. S3 is the source of truth. A
mirror of that prefix lives in this repository under `assets/midi/`, including
the `.mid` files and each group's `manifest.json`. The groups are `foxtrot`,
`jazz`, `ragtime`, `blues`, `joplin`, `unclassified`, and `classical`. Refresh
the copy with `AWS_PROFILE=gonetlogo aws s3 sync s3://sapienexmachina-landing-457504029722/assets/midi/ assets/midi/`.

The library is public domain. The player-piano rolls were published in
1930 or earlier and come from pianorollmusic.org. The typeset scores
come from the Mutopia Project and are public domain. A few older files
already on the CDN, whose origin is unknown, are kept in place.

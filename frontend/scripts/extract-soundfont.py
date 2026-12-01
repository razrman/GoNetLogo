#!/usr/bin/env python3
"""Build per-instrument FluidR3 GM sample files for the web UI.

Reads FluidR3_GM.sf2 (Frank Wen, MIT) and writes one .gms file per General
MIDI program plus the Standard drum kit. Stereo pairs keep the left channel.
Each zone keeps the soundfont's key range, root key, tune, and loop; notes
between sampled keys are pitch-shifted at playback.

The Debian fluid-soundfont-gm 3.1-6 package ships this file at
/usr/share/sounds/sf2/FluidR3_GM.sf2 (sha256 below). The bytes are not
committed. They are uploaded to the landing-site CDN; see
scripts/upload-soundfont.sh.

  python3 frontend/scripts/extract-soundfont.py /path/to/FluidR3_GM.sf2 build/soundfont/v1
"""

from __future__ import annotations

import array
import hashlib
import json
import math
import struct
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

EXPECTED_SHA256 = "74594e8f4250680adf590507a306655a299935343583256f3b722c48a1bc1cb0"
OUT_RATE = 32000
BITRATE = "64k"
MAX_ONESHOT = 6.0
MAX_LOOP = 4.5
SHORT_LOOP = 0.12

GEN_KEY = 43
GEN_VEL = 44
GEN_COARSE = 51
GEN_FINE = 52
GEN_INSTRUMENT = 41
GEN_SAMPLE = 53
GEN_MODE = 54
GEN_SCALE = 56
GEN_ROOT = 58
GEN_ATTEN = 48
GEN_LOOP_START = 2
GEN_LOOP_END = 3
GEN_LOOP_START_COARSE = 45
GEN_LOOP_END_COARSE = 50

MIT = """\
Fluid (R3) General MIDI SoundFont
Copyright (c) 2000-2002, 2008 Frank Wen <getfrank@gmail.com>
Copyright (c) 2008 Toby Smithe

The samples in this directory are derived from FluidR3_GM.sf2, Release 3 of
Frank Wen's Fluid soundfont. GoNetLogo keeps one General MIDI program per
file (and the Standard drum kit), uses the left channel of stereo pairs,
keeps the velocity layer that contains velocity 100, and encodes each zone
as mono MP3 so the browser can load an instrument the first time a model
plays it. Loop points and key ranges follow the soundfont. A note between
two sampled keys is pitch-shifted from the nearest recorded root.

Source package: Debian fluid-soundfont-gm 3.1-6
Source file: FluidR3_GM.sf2
SHA-256: {sha}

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
"""


def signed(u: int) -> int:
    return struct.unpack("<h", struct.pack("<H", u & 0xFFFF))[0]


def chunks(buf: bytes, start: int, end: int):
    pos = start
    while pos + 8 <= end:
        cid = buf[pos : pos + 4]
        size = int.from_bytes(buf[pos + 4 : pos + 8], "little")
        yield cid, pos + 8, size
        pos = pos + 8 + size + (size & 1)


def load_sf2(path: Path):
    data = path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != EXPECTED_SHA256:
        raise SystemExit(f"{path}: sha256 {digest} != {EXPECTED_SHA256}")
    pd = None
    smpl_off = smpl_size = None
    for cid, off, size in chunks(data, 12, 8 + int.from_bytes(data[4:8], "little")):
        if cid != b"LIST":
            continue
        kind = data[off : off + 4]
        subs = list(chunks(data, off + 4, off + size))
        if kind == b"sdta":
            for c, o, s in subs:
                if c == b"smpl":
                    smpl_off, smpl_size = o, s
        elif kind == b"pdta":
            pd = {c: (o, s) for c, o, s in subs}
    if pd is None or smpl_off is None:
        raise SystemExit("not a SoundFont")

    def records(name: bytes, size: int):
        o, s = pd[name]
        return o, s // size

    def zones(bag_name: bytes, gen_name: bytes):
        bo, bn = records(bag_name, 4)
        go, _gn = records(gen_name, 4)
        idxs = [struct.unpack_from("<H", data, bo + i * 4)[0] for i in range(bn)]
        out = []
        for i in range(len(idxs) - 1):
            gens = {}
            for gi in range(idxs[i], idxs[i + 1]):
                oper, amt = struct.unpack_from("<HH", data, go + gi * 4)
                gens[oper] = amt
            out.append(gens)
        return out

    pzones = zones(b"pbag", b"pgen")
    izones = zones(b"ibag", b"igen")
    po, pn = records(b"phdr", 38)
    presets = []
    for i in range(pn):
        base = po + i * 38
        name = data[base : base + 20].split(b"\0", 1)[0].decode("latin1")
        preset, bank, bag = struct.unpack_from("<HHH", data, base + 20)
        presets.append({"name": name, "preset": preset, "bank": bank, "bag": bag})
    io, ni = records(b"inst", 22)
    instruments = []
    for i in range(ni):
        base = io + i * 22
        name = data[base : base + 20].split(b"\0", 1)[0].decode("latin1")
        bag = struct.unpack_from("<H", data, base + 20)[0]
        instruments.append({"name": name, "bag": bag})
    so, ns = records(b"shdr", 46)
    samples = []
    for i in range(ns - 1):
        base = so + i * 46
        name = data[base : base + 20].split(b"\0", 1)[0].decode("latin1")
        start, end, sl, el, rate = struct.unpack_from("<5I", data, base + 20)
        pitch, corr, link, stype = struct.unpack_from("<BbHH", data, base + 40)
        samples.append(
            {
                "name": name,
                "start": start,
                "end": end,
                "sl": sl,
                "el": el,
                "rate": rate,
                "pitch": pitch,
                "corr": corr,
                "stype": stype,
            }
        )
    return {
        "data": data,
        "smpl_off": smpl_off,
        "smpl_size": smpl_size,
        "pzones": pzones,
        "izones": izones,
        "presets": presets,
        "instruments": instruments,
        "samples": samples,
        "sha": digest,
    }


def resolve(zones, id_gen: int):
    if not zones:
        return []
    glob = {}
    start = 0
    if id_gen not in zones[0]:
        glob = zones[0]
        start = 1
    out = []
    for zone in zones[start:]:
        if id_gen not in zone:
            continue
        merged = dict(glob)
        merged.update(zone)
        out.append(merged)
    return out


def pair(value: int, default: tuple[int, int]) -> tuple[int, int]:
    if value is None:
        return default
    return value & 0xFF, (value >> 8) & 0xFF


def choose_regions(sf, bank: int, program: int):
    presets = sf["presets"]
    hit = None
    for i, preset in enumerate(presets[:-1]):
        if preset["bank"] == bank and preset["preset"] == program:
            hit = i
            break
    if hit is None:
        return []
    pslice = sf["pzones"][presets[hit]["bag"] : presets[hit + 1]["bag"]]
    by_key: dict[int, list] = {}
    for pz in resolve(pslice, GEN_INSTRUMENT):
        inst_i = pz[GEN_INSTRUMENT]
        if inst_i >= len(sf["instruments"]) - 1:
            continue
        inst = sf["instruments"][inst_i]
        islice = sf["izones"][inst["bag"] : sf["instruments"][inst_i + 1]["bag"]]
        pk0, pk1 = pair(pz.get(GEN_KEY), (0, 127))
        pv0, pv1 = pair(pz.get(GEN_VEL), (0, 127))
        for iz in resolve(islice, GEN_SAMPLE):
            sid = iz[GEN_SAMPLE]
            if sid >= len(sf["samples"]):
                continue
            sample = sf["samples"][sid]
            ch = sample["stype"] & 0x0F
            if ch not in (1, 2, 4):
                continue
            ik0, ik1 = pair(iz.get(GEN_KEY), (0, 127))
            iv0, iv1 = pair(iz.get(GEN_VEL), (0, 127))
            lo, hi = max(pk0, ik0), min(pk1, ik1)
            vlo, vhi = max(pv0, iv0), min(pv1, iv1)
            if lo > hi or vlo > vhi:
                continue
            if vlo <= 100 <= vhi:
                dist = 0
            else:
                dist = min(abs(100 - vlo), abs(100 - vhi))
            ch_rank = {1: 0, 4: 1, 2: 2}[ch]
            rank = (dist, ch_rank, sid)
            cand = (rank, iz, pz)
            for key in range(lo, hi + 1):
                cur = by_key.get(key)
                if cur is None or rank < cur[0]:
                    by_key[key] = cand
    regions = []
    current = None
    for key in range(128):
        cand = by_key.get(key)
        if cand is None:
            if current:
                regions.append(current)
                current = None
            continue
        sid = cand[0][2]
        iz, pz = cand[1], cand[2]
        sample = sf["samples"][sid]
        root = iz[GEN_ROOT] if GEN_ROOT in iz and iz[GEN_ROOT] <= 127 else sample["pitch"]
        tune = sample["corr"]
        tune += signed(iz.get(GEN_FINE, 0)) + signed(iz.get(GEN_COARSE, 0)) * 100
        tune += signed(pz.get(GEN_FINE, 0)) + signed(pz.get(GEN_COARSE, 0)) * 100
        scale = iz.get(GEN_SCALE, 100)
        if scale < 1 or scale > 200:
            scale = 100
        atten = signed(iz.get(GEN_ATTEN, 0)) + signed(pz.get(GEN_ATTEN, 0))
        gain = 10 ** (-atten / 200.0)
        gain = min(1.5, max(0.2, gain))
        mode = iz.get(GEN_MODE, 0)
        loop = None
        if mode in (1, 3):
            sl = sample["sl"] + signed(iz.get(GEN_LOOP_START, 0)) + signed(iz.get(GEN_LOOP_START_COARSE, 0)) * 32768
            el = sample["el"] + signed(iz.get(GEN_LOOP_END, 0)) + signed(iz.get(GEN_LOOP_END_COARSE, 0)) * 32768
            rel_sl = sl - sample["start"]
            rel_el = el - sample["start"]
            span = sample["end"] - sample["start"]
            if 0 <= rel_sl < rel_el <= span and rel_el - rel_sl >= 16:
                loop = (rel_sl, rel_el)
        sig = (sid, root, tune, scale, round(gain, 4), loop)
        if current and current["sig"] == sig and current["hi"] + 1 == key:
            current["hi"] = key
            continue
        if current:
            regions.append(current)
        current = {
            "lo": key,
            "hi": key,
            "root": int(root) & 127,
            "tune": int(tune),
            "scale": int(scale),
            "gain": gain,
            "loop": loop,
            "sid": sid,
            "sig": sig,
        }
    if current:
        regions.append(current)
    return regions


def pcm_for(sf, region) -> tuple[bytes, int, tuple[float, float] | None]:
    sample = sf["samples"][region["sid"]]
    start, end, rate = sample["start"], sample["end"], sample["rate"]
    if rate <= 0 or end <= start:
        raise RuntimeError(f"bad sample {sample['name']}")
    off = sf["smpl_off"]
    raw = sf["data"][off + start * 2 : off + end * 2]
    pcm = array.array("h")
    pcm.frombytes(raw)
    if sys.byteorder != "little":
        pcm.byteswap()
    loop = region["loop"]
    if loop is None:
        cap = int(rate * MAX_ONESHOT)
        if len(pcm) > cap:
            pcm = pcm[:cap]
        pcm = trim_tail(pcm, rate)
        if len(pcm) < 128:
            pcm.extend([0] * (128 - len(pcm)))
        return to_bytes(pcm), rate, None
    sl, el = loop
    sl = max(0, min(sl, len(pcm) - 2))
    el = max(sl + 1, min(el, len(pcm)))
    pcm = pcm[:el]
    cap = int(rate * MAX_LOOP)
    if len(pcm) > cap:
        drop = len(pcm) - cap
        pcm = pcm[drop:]
        sl = max(0, sl - drop)
        el = len(pcm)
    loop_len = el - sl
    if SHORT_LOOP * rate > loop_len >= 8:
        attack = pcm[:sl]
        cycle = pcm[sl:el]
        tiles = max(1, math.ceil((rate * 0.5) / loop_len))
        tiled = array.array("h")
        for _ in range(tiles):
            tiled.extend(cycle)
        pcm = attack + tiled
        sl = len(attack)
        el = len(pcm)
    if len(pcm) < 128:
        pcm.extend([0] * (128 - len(pcm)))
        el = len(pcm)
    frac0 = sl / len(pcm)
    frac1 = el / len(pcm)
    if frac1 - frac0 < 0.08:
        frac0, frac1 = 0.12, 0.88
    return to_bytes(pcm), rate, (frac0, frac1)


def trim_tail(pcm: array.array, rate: int) -> array.array:
    keep = max(8, int(rate * 0.02))
    if len(pcm) <= keep:
        return pcm
    i = len(pcm) - 1
    while i > keep and abs(pcm[i]) < 256:
        i -= 32
    i = min(len(pcm) - 1, i + 32)
    while i > keep and abs(pcm[i]) < 256:
        i -= 1
    return pcm[: min(len(pcm), i + 1 + keep)]


def to_bytes(pcm: array.array) -> bytes:
    if sys.byteorder != "little":
        pcm = array.array("h", pcm)
        pcm.byteswap()
    return pcm.tobytes()


def encode_mp3(pcm: bytes, rate: int) -> bytes:
    proc = subprocess.run(
        [
            "ffmpeg",
            "-v",
            "error",
            "-f",
            "s16le",
            "-ar",
            str(rate),
            "-ac",
            "1",
            "-i",
            "pipe:0",
            "-ar",
            str(OUT_RATE),
            "-ac",
            "1",
            "-codec:a",
            "libmp3lame",
            "-b:a",
            BITRATE,
            "-f",
            "mp3",
            "pipe:1",
        ],
        input=pcm,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        check=False,
    )
    if proc.returncode != 0 or len(proc.stdout) < 64:
        raise RuntimeError(proc.stderr.decode("utf-8", "replace")[:500] or "ffmpeg produced no audio")
    return proc.stdout


def write_bank(path: Path, kind: int, regions: list[dict], blobs: list[bytes]) -> None:
    out = bytearray()
    out += b"GNMS"
    out += bytes((1, kind))
    out += struct.pack("<H", len(blobs))
    for blob in blobs:
        out += struct.pack("<I", len(blob))
        out += blob
    out += struct.pack("<H", len(regions))
    for region in regions:
        if region["loopFrac"] is None:
            loop0 = loop1 = 0xFFFF
        else:
            loop0 = max(0, min(10000, int(round(region["loopFrac"][0] * 10000))))
            loop1 = max(0, min(10000, int(round(region["loopFrac"][1] * 10000))))
            if loop1 <= loop0:
                loop0 = loop1 = 0xFFFF
        gain = max(0, min(65535, int(round(region["gain"] * 1000))))
        tune = max(-32768, min(32767, int(region["tune"])))
        out += struct.pack(
            "<BBBBhHHHH",
            region["lo"],
            region["hi"],
            region["root"],
            region["scale"],
            tune,
            gain,
            loop0,
            loop1,
            region["blob"],
        )
    path.write_bytes(out)


def netlogo_names(repo: Path) -> list[str]:
    text = (repo / "pkg/nl/ext/sound/names.go").read_text()
    block = text.split("var instrumentNames = []string{")[1].split("}")[0]
    names = []
    for line in block.splitlines():
        line = line.strip().strip(",")
        if line.startswith('"') and line.endswith('"'):
            names.append(line[1:-1])
    if len(names) != 128:
        raise SystemExit(f"expected 128 instrument names, got {len(names)}")
    return names


def main() -> None:
    repo = Path(__file__).resolve().parents[2]
    src = Path(sys.argv[1] if len(sys.argv) > 1 else "/tmp/sfwork/usr/share/sounds/sf2/FluidR3_GM.sf2")
    out_dir = Path(sys.argv[2] if len(sys.argv) > 2 else repo / "build/soundfont/v1")
    out_dir.mkdir(parents=True, exist_ok=True)
    sf = load_sf2(src)
    names = netlogo_names(repo)
    plans = []
    for program in range(128):
        regions = choose_regions(sf, 0, program)
        if not regions:
            raise SystemExit(f"program {program} {names[program]} has no samples")
        plans.append((program, names[program], regions))
    drums = choose_regions(sf, 128, 0)
    if len(drums) < 40:
        raise SystemExit(f"standard drum kit has {len(drums)} zones")
    plans.append(("drums", "DRUMS", drums))

    encoded: dict[bytes, int] = {}
    work = []
    for _ident, _name, regions in plans:
        for region in regions:
            pcm, rate, frac = pcm_for(sf, region)
            region["loopFrac"] = frac
            digest = hashlib.sha1(pcm).digest()
            region["digest"] = digest
            if digest not in encoded:
                encoded[digest] = len(work)
                work.append((digest, pcm, rate))

    print(f"encoding {len(work)} samples for {len(plans)} files", flush=True)
    done = 0
    mp3s: dict[bytes, bytes] = {}
    with ThreadPoolExecutor(max_workers=8) as pool:
        futs = [(digest, pool.submit(encode_mp3, pcm, rate)) for digest, pcm, rate in work]
        for digest, fut in futs:
            mp3s[digest] = fut.result()
            done += 1
            if done % 50 == 0 or done == len(futs):
                print(f"  {done}/{len(futs)}", flush=True)

    manifest = []
    total = 0
    for ident, name, regions in plans:
        blobs = []
        index_of = {}
        for region in regions:
            digest = region["digest"]
            if digest not in index_of:
                index_of[digest] = len(blobs)
                blobs.append(mp3s[digest])
            region["blob"] = index_of[digest]
        kind = 2 if ident == "drums" else 1
        filename = "drums.gms" if ident == "drums" else f"{ident}.gms"
        path = out_dir / filename
        write_bank(path, kind, regions, blobs)
        size = path.stat().st_size
        total += size
        manifest.append(
            {
                "file": filename,
                "program": ident if ident == "drums" else ident,
                "name": name,
                "bytes": size,
                "regions": len(regions),
                "samples": len(blobs),
            }
        )

    notice = MIT.format(sha=sf["sha"])
    (out_dir / "NOTICE").write_text(notice)
    (out_dir / "manifest.json").write_text(json.dumps({"totalBytes": total, "files": manifest}, indent=2) + "\n")
    glock = next(item for item in manifest if item["program"] == 9)
    print(json.dumps({"totalBytes": total, "files": len(manifest), "glockenspiel": glock["bytes"], "largest": max(manifest, key=lambda i: i["bytes"])}, indent=2))


if __name__ == "__main__":
    main()

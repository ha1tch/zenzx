#!/usr/bin/env python3
"""gen_curves.py - the curve data for curvebank.asm, and what a correct run leaves in memory.

The Z80 program does no arithmetic on the curves; this script does it all beforehand:

    python3 gen_curves.py                      writes curves.bin, 40 frames of 256 bytes, and
                                               crctab.bin, the CRC table the checksum uses
    python3 gen_curves.py --check debug/curvebank.sym
                                               writes debug/curvebank-check.zen, the pass/fail
                                               script, from the symbol file of the build
    python3 gen_curves.py --frames FILE        writes the 40 rendered thirds (81920 bytes), the
                                               memory a correct run leaves in banks 1, 3, 4, 6, 7

A frame in curves.bin is 256 bytes, the y of the curve for each x (0..255), y in 0..63: the row
of the third the point goes on. The program plots each point and its mirror, 63 - y, so one
curve makes a ribbon.

The render below is the program's, written the other way round: a third is 2048 bytes laid out
as the screen is (the byte for x, y is at (y & 7) * 256 + (y >> 3) * 32 + (x >> 3), bit
0x80 >> (x & 7)), the top and bottom rows are drawn solid, then the curve and its mirror are
plotted. Five banks of eight thirds: bank 1 holds frames 0-7, bank 3 frames 8-15, bank 4 frames
16-23, bank 6 frames 24-31 and bank 7 frames 32-39, each exactly full (8 * 2048 = 16384).
"""
import math
import sys

FRAMES = 40
WIDTH = 256
THIRD = 2048
BANK_LIST = [1, 3, 4, 6, 7]                       # the free banks of a running 128K
BANKS = [BANK_LIST[k // 8] for k in range(FRAMES)]
OFFSETS = [(k % 8) * THIRD for k in range(FRAMES)]


def curve(f, x):
    """One cycle across the third drifting left, and three small ones drifting right twice as
    fast; 40 frames make a whole number of cycles of both, so the loop has no seam."""
    return (32 + 22 * math.sin(2 * math.pi * (x / WIDTH - f / FRAMES))
            + 4 * math.sin(2 * math.pi * (3 * x / WIDTH + 2 * f / FRAMES)))


def _crc_table():
    out = []
    for i in range(256):
        c = i << 8
        for _ in range(8):
            c = ((c << 1) ^ 0x1021) & 0xFFFF if c & 0x8000 else (c << 1) & 0xFFFF
        out.append(c)
    return out


CRC_TABLE = _crc_table()


def rnd(v):
    return int(math.floor(v + 0.5))


def tables():
    """The y of each x for each frame, checked: on the third, no gap between neighbours."""
    out = []
    for f in range(FRAMES):
        ys = [rnd(curve(f, x)) for x in range(WIDTH)]
        assert all(2 <= y <= 61 for y in ys) and all(2 <= 63 - y <= 61 for y in ys), "off the third"
        assert all(abs(a - b) <= 1 for a, b in zip(ys, ys[1:])), "a gap in the curve"
        out.append(ys)
    return out


def render(ys):
    buf = bytearray(THIRD)
    for i in range(32):
        buf[i] = 0xFF                       # y = 0
        buf[0x700 + 0xE0 + i] = 0xFF        # y = 63
    for x, y in enumerate(ys):
        for yy in (y, 63 - y):
            buf[((yy & 7) << 8) | ((yy >> 3) << 5) | (x >> 3)] |= 0x80 >> (x & 7)
    return bytes(buf)


def checksum(data):
    """The program's checksum of a third: CRC-16/CCITT-FALSE (polynomial 0x1021, start 0xFFFF)
    over its 2048 bytes. A plain sum would be the same for every frame (each x puts one bit
    in the same column), and so would a Fletcher sum or a multiply-and-add (a curve moves a
    point by multiples of 32 and 256 bytes); a CRC knows where every bit is."""
    crc = 0xFFFF
    for b in data:
        crc = ((crc << 8) & 0xFFFF) ^ CRC_TABLE[(crc >> 8) ^ b]
    return crc


def write_curves(path, tabs):
    with open(path, "wb") as f:
        for ys in tabs:
            f.write(bytes(ys))
    with open("crctab.bin", "wb") as f:           # the high bytes of the table, then the low
        f.write(bytes(c >> 8 for c in CRC_TABLE))
        f.write(bytes(c & 255 for c in CRC_TABLE))


def write_check(sym_path, out_path, frames):
    syms = {}
    with open(sym_path) as f:
        for line in f:
            parts = line.split()
            if len(parts) == 3 and parts[1] == "EQU":
                syms[parts[0]] = int(parts[2].rstrip("Hh"), 16)
    sums = [checksum(fr) for fr in frames]
    assert len(set(sums)) == FRAMES, "two frames have the same checksum"
    # Bytes that tell the frames apart: add offsets until every frame's values are unique.
    chosen = []
    cands = [o for o in range(0x20, 0x700) if len({fr[o] for fr in frames}) > 8]
    while True:
        keys = [tuple(fr[o] for o in chosen) for fr in frames]
        if chosen and len(set(keys)) == FRAMES:
            break
        best = max(cands, key=lambda o: len({tuple(fr[p] for p in chosen + [o]) for fr in frames}))
        chosen.append(best)
        assert len(chosen) <= 6, "no small set of bytes tells the frames apart"
    lines = [
        "# Pass/fail: all 40 thirds built, each in its own place in banks 1, 3, 4, 6 and 7, with",
        "# the contents the Python render says. Written by gen_curves.py --check from this build's",
        "# symbol file; run from the folder that holds curvebank.bin:",
        "#   zenzx-headless -model=128k -bin=curvebank.bin -binaddr=0x8000 -script=debug/curvebank-check.zen -frames=1500",
        "#",
        "# A frame is checked by its top and bottom rows (solid), by %d bytes picked because no other"
        % len(chosen),
        "# frame has the same values at all of them, and by the checksum the program made of it,",
        "# read back from the bank, in frame_sum (its CRC-16, as in gen_curves.py). One check a frame,",
        "# so that none is scheduled on top of another.",
        "0    sym        debug/curvebank.sym",
        "wait-mem   built == 40   timeout=20s",
        "1    expect-screen   0   curvebank.asm",
    ]
    for k in range(FRAMES):
        bank, off = BANKS[k], OFFSETS[k]
        lines.append("# frame %d: bank %d, offset 0x%04X" % (k, bank, off))
        lines.append("1    expect-mem   %d:%04X   == 255" % (bank, off))
        lines.append("1    expect-mem   %d:%04X   == 255" % (bank, off + 0x7E0))
        for o in chosen:
            lines.append("1    expect-mem   %d:%04X   == %d" % (bank, off + o, frames[k][o]))
        lines.append("1    expect-mem   0x%04X   u16 == %d" % (syms["frame_sum"] + 2 * k, sums[k]))
    lines += [
        "# the animation is running: the frame shown moves on, and C000 holds the home bank",
        "wait-mem   shown == 20   timeout=20s",
        "1    expect-mem   bankm   == 16",
        "0    quit",
    ]
    n = 0
    spaced = []
    for line in lines:                      # a check to a frame, from the last wait-mem
        if line.startswith("wait-mem"):
            n = 0
        if line.startswith("1    "):
            n += 1
            line = "%-4d %s" % (n, line[5:])
        spaced.append(line)
    with open(out_path, "w") as f:
        f.write("\n".join(spaced) + "\n")
    return sums, chosen


def main(argv):
    tabs = tables()
    frames = [render(ys) for ys in tabs]
    if len(argv) == 1:
        write_curves("curves.bin", tabs)
        print("curves.bin: %d bytes, crctab.bin: 512" % (FRAMES * WIDTH))
        for k, fr in enumerate(frames):
            print("frame %2d  bank %d  0x%04X  checksum 0x%04X" % (k, BANKS[k], OFFSETS[k], checksum(fr)))
    elif argv[1] == "--check" and len(argv) == 3:
        sums, chosen = write_check(argv[2], "debug/curvebank-check.zen", frames)
        print("debug/curvebank-check.zen: bytes at", ", ".join("0x%03X" % o for o in chosen))
    elif argv[1] == "--frames" and len(argv) == 3:
        with open(argv[2], "wb") as f:
            for fr in frames:
                f.write(fr)
    else:
        sys.exit(__doc__)


if __name__ == "__main__":
    main(sys.argv)

# Sinistar+ - widescreen native port

Williams' 1982 Sinistar as a native Go + Ebitengine program, re-laid-out for 16:9 with the read-outs and the
scanner in the side bars, side-panel statistics, achievements and saved battery RAM (high scores and the game's own
settings).

![Sinistar+ in widescreen, with the stats panels](docs/screenshot.png)

## How it works (honest version)

This is **not** a routine-by-routine rewrite. It is a native Go port of the Williams first-generation board as
Sinistar uses it, following MAME's `williams` driver:

- a 6809E at 1 MHz and the SC1 blitter (with Sinistar's clipping window);
- 48K of bitmap video RAM and the 16-colour palette;
- three 6821 PIAs, including the 49-way joystick;
- the battery-backed CMOS RAM;
- the sound board: a 6808 with its 8-bit DAC and the HC-55516 speech decoder ("Beware, I live!").

The original ROMs run unmodified on top of it. The ROMs are never included and are loaded at runtime.

## Files you need

**sinistar.zip** - your own copy of the MAME `sinistar` set (revision 3). Put it next to the program, in a `roms`
folder, the working directory or your home folder, or drag it onto the exe. Files are matched by CRC.

The first time it runs, the game restores its factory settings; the program presses Advance for you.

## Controls

| Key | Action |
| --- | --- |
| Arrows / WASD | Fly (the 49-way stick at full deflection) |
| Z / Space / Left Ctrl | Fire |
| X / Left Alt / Left Shift | Sinibomb |
| 5 / 6 | Coin |
| 1 / 2 | Start |
| L | Widescreen / original upright |
| P | Panels on / off |
| F1 | Advance (the game's settings and tests) |
| F2 | Auto Up / Manual Down |
| F3 | Reset |
| F11 | Full screen |
| Esc | Quit |

**Gamepad:**

| Button | Action |
| --- | --- |
| Left stick | Fly - analog, the 49-way stick's 7 positions an axis |
| D-pad | Fly at full deflection |
| A | Fire |
| B | Sinibomb |
| Select | Coin |
| Start | 1 player |
| X or Y | 2 players |
| Right bumper | Change view |
| Left bumper | Panels |
| Right stick click | Reset |
| Hold Select + Start | Quit |

## Widescreen and the Plus panels

The upright picture is 240x292. In play, the playfield sits in the middle of a 520x292 canvas. The
player read-outs (sinibombs, score, bonus, ships) and the long-range scanner move into the side bars. The
attract mode and the high score tables are shown whole.

The panels show:

- **This game:** Sinistars destroyed, pieces blasted off the Sinistar, crystals caught, workers, warriors,
  planetoid hits and ships lost.
- **This ship:** kills, and the sinibombs on board.
- **All time:** games, best score, Sinistars, most in a game, pieces, crystals, most bombs carried, workers,
  warriors, planetoid hits, ships lost. Saved in `stats.json`.

The counts come from the game's own scoring routine and the routine that calls it.

## Achievements

Eleven MonroeWorld achievements:

- catch a crystal, and carry a full bay of 20 sinibombs;
- 25 workers and 10 warriors in a game;
- blast a piece off the Sinistar;
- destroy the Sinistar, twice in a game, and without losing a ship;
- 200 planetoid hits in a game;
- 25,000 and 100,000 points.

Progress is shared with MonroeWorld's Arcade++.

## Battery RAM and settings

The CMOS RAM holds the high score tables and the game's own options. It is saved and put back at start up. To
change the options, press F1 (Advance) for the game's own settings screens. "Reset high scores" in
Arcade++ clears the CMOS RAM.

## Building

```
go build ./cmd/sinistar
```

Windows builds need no C compiler. Linux needs `libgl1-mesa-dev xorg-dev libasound2-dev`.

Development tools:

- `cmd/explore` - headless play, frames, RAM dumps, write and call logs.
- `cmd/upshot` - PNGs; `WIDE=1` for the widescreen layout.
- `cmd/dis` - a 6809 disassembly of the program.

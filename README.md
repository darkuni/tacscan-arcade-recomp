# Tac/Scan (Sega, 1982) - native port

Sega's 1982 *Tac/Scan* (G80 vector hardware) as a native Go + Ebitengine program, built from the Star Trek
port: the same board, ported to Go, with your original ROMs running unmodified on top (loaded at runtime, never
included). Video uses the Star Wars vector renderer on a vertical (3:4) screen, the way the cabinet's monitor
sat. No pixel framebuffer.

## Running

Put `tacscan.zip` (MAME `tacscan` set) next to the program. Files are matched by CRC.

## Controls

| Input | Action |
|---|---|
| Mouse left / right | Spinner: turn the squadron (mouse is captured while playing; Esc / menu releases it) |
| Arrows / A, D | Spinner |
| Left click / Z / Space | Fire |
| Right click / X | Button 2 |
| 1 / 2 | Start |
| 5 | Coin |
| R | Reverse spinner |
| P | Tac/Scan+ panels on / off |
| Esc / Tab | Settings menu (pauses, releases mouse) |
| F2 / F3 / F11 | Look preset / FPS / full screen |

**Gamepad:** left stick or D-pad = spinner, A / RT = fire, B / LT = button 2, Start = start, Select = coin,
right bumper = menu, hold Select + Start to quit.

## Tac/Scan+ panels and achievements

The upright tube leaves black space beside it on a widescreen display; Tac/Scan+ fills it with statistics:

- **Score:** the score moves off the tube into the left panel during play, and the high score sits at the top
  of the right one. With the panels off (P), the game's own read-outs come back.
- **This game:** waves cleared, waves cleared without losing a ship, hits, the best single hit (a cleared wave's
  bonus counts), the biggest squadron and ships lost.
- **This wave:** hits, ships in formation and in reserve.
- **All time:** games, best score, waves, most in a game, clean waves, hits, best hit, biggest squadron, ships lost.
  Saved in `stats.json` beside the settings.

The counts come from the game's RAM: the score, the formation and reserve, and the byte that marks a cleared wave's
bonus.

Eight MonroeWorld achievements: the first hit; clear a wave, 5 waves and 10 waves in one game; clear a wave without
losing a ship; 10,000, 50,000 and 100,000 points. Progress is shared with MonroeWorld's Arcade++.

## DIP switches

**DIP SWITCHES** in the settings menu (Esc) opens the board's switch banks, drawn as they sit on the PCB: click any
switch to flip it, or click a setting to step through its values (from MAME's `segag80v` driver: cabinet, demo
sounds, number of ships, difficulty, bonus life, coinage). Press **RESET** after a change so the game starts up with
the new switches; **DEFAULTS** puts the factory settings back. The switches are saved with your settings.

## High scores

The high-score table is kept between sessions (MAME hiscore.dat's `tacscan` entry), in the same file Arcade++ uses.

## Status

- Z80 main board (315-0076 security chip, wait states, multiplier, spinner, interrupts) and the Sega vector
  generator, with MAME's `FLIP_X ^ ROT270` orientation.
- Sound: the Universal Sound Board (8035 running the uploaded program, 3 x 8253, noise, RC filters), straight to the
  speaker (Tac/Scan has no speech board). `TACSCAN_NOAUDIO=1` runs without an audio device.

## Tools

```
go run ./cmd/shot roms.zip out [-coin 3 -start 4 -spin 2] 10 15   # headless vector PNGs
go run ./cmd/wav  roms.zip out.wav 30 3 4                        # headless audio capture
```

## Releases

Publishing a GitHub release runs `.github/workflows/release.yml`: `tacscan.exe`, `TacScan-linux.tar.gz`
(Steam Deck / SteamOS), `TacScan-mac.zip`.

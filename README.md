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
| Esc / Tab | Settings menu (pauses, releases mouse) |
| F2 / F3 / F11 | Look preset / FPS / full screen |

**Gamepad:** left stick or D-pad = spinner, A / RT = fire, B / LT = button 2, Start = start, Select = coin,
right bumper = menu, hold Select + Start to quit.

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

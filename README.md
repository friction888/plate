# Plate

A partly automated to-do board for what waits on **you**. Tell Plate where to look (a folder, your projects, your
music, your websites, your home server) and it makes the cards by itself: a new shoot to edit, a new mixdown to hear,
a site that's down. When the thing is done, the card goes away on its own. Your own tasks sit next to them on one
board: zones like Today and This week above a grid of cards coloured by area.

![The board: zones on top, the Inbox below, areas and actions in the sidebar](docs/board.png)

## What it does

- **Your own tasks**, each with an area (Home, Work, Music…), an action (Listen, Decide, Try, Do, Read, Write), notes, a
  due date, steps, links, a picture, a time estimate and a repeat. Drag them into zones and into any order; cards
  glide when they move. Zones can pull in tasks that are due soon.
- **Tasks that find themselves**, through rules (Settings → Rules). Each rule sets the area, action, zone, a due date
  and whether a card leaves when its thing is gone. A rule watches one of these:
  - **New folders or new files** in a folder: only what turns up after you made the rule.
  - **A section in a file**, e.g. your to-dos in projects: lines under `## <your name>` in each project's `TODO.md`.
    Ticking the card ticks the line (`- [x]`). Made for coding agents: see below.
  - **The newest file in each folder**, e.g. the newest mixdown of each song, playable on the card; a new render
    comes back.
  - **Folders not done yet:** each folder is a card until it counts as done: a folder next to it with its name plus a
    word ("KidsFest - Edited"), a folder inside it ("KidsFest/Edited"), or a folder with its name in another place.
  - **Websites down**, or with an HTTPS certificate that runs out within two weeks.
  - **A home server** over SSH: updates or a restart waiting, failed services, containers down, full disks, late
    backups.
  - **Home Assistant:** low or silent batteries, lamps and plugs offline.
  - **Yesterday in a notes folder:** what changed in a git folder yesterday, as one Read card.
- A card's source line opens what it's about: the project's `TODO.md`, the song's REAPER project, the photo folder,
  the website. Each rule can pick the program its cards open with.
- Light and dark theme, four colour themes, card sizes, and pictures that pick themselves (a project's screenshot
  or logo, a shoot's newest photo).
- Export and import all your data, start on login, and notifications when new tasks land.
- **Tasks from an AI or a script:** each line added to `~/.local/share/plate/inbox.md` (`- Title — details`) becomes
  one of your own tasks within a minute, and the file is emptied. Tell your assistant to "put this in Plate" by
  adding that to its instructions.
- Steps can be ticked right on the card; each rule can say which program its cards open in.

![Editing a task: area, action, zone, due date, time, repeat, steps and links](docs/edit.png)

The first time, a start screen lets you pick your areas and turn on the rules for what Plate found on your computer.
Everything else is in Settings.

![The start screen: pick areas, turn on sources](docs/start.png)

![Settings: look, areas, zones, sources and data](docs/settings.png)

![The board in the light theme](docs/light.png)

## With a coding agent

If you build things with Claude Code, Codex, Gemini CLI, Antigravity, Cursor or another coding agent, the agent
often ends up waiting on you: a decision, a test only you can do, an OK. Tell it to write those down where Plate
looks. Put this in your `AGENTS.md`, `CLAUDE.md` or `GEMINI.md` (use your own name: Plate's heading is your first
name, or what you set in its rule under Settings → Rules):

```markdown
Things only I can do (decide, test, listen, give an OK) go under `## Alex` in this project's TODO.md,
one per line: `- [ ] Short title — details`. Tick the line when it's done.
```

Plate turns each line into a card (the title on the card, the details as its note), sorted into your Inbox with
the project's name. Ticking the card ticks the line, so the agent sees it's done.

## Install

Plate runs on **Linux** (made on KDE Plasma; other desktops should work). It needs WebKitGTK 4.1, which most
distributions have (Arch: `webkit2gtk-4.1`, Debian and Ubuntu: `libwebkit2gtk-4.1-0`).

**Arch Linux and friends (CachyOS, EndeavourOS, Manjaro):** a package of the latest release, in this folder:

```bash
cd aur/plate-bin && makepkg -si
```

**From a release:** download `plate-linux-amd64.tar.gz` from the
[Releases](https://github.com/friction888/plate/releases) page, unpack it and run `./install.sh`. That puts Plate in
your app menu (`~/.local/bin/plate`, `plate.desktop`, an icon). Run it again to update.

**From source:** you need [Go](https://go.dev/dl/) and the [Wails](https://wails.io) CLI
(`go install github.com/wailsapp/wails/v2/cmd/wails@latest`). Then, in this folder:

```bash
./install.sh
```

`~/go/bin/wails dev` runs Plate with live reload while you change `frontend/`; `go test ./...` runs the tests.

## Where things are

- Your data: `~/.local/share/plate/plate.json` (one file; Settings → Data → Export makes a copy).
- Plate only reads the folders, sites and services you point it to. The one change it makes outside its own data
  is ticking a line in a project's `TODO.md` when you tick that card.
- The app is Go ([Wails](https://wails.io)) around one web page (`frontend/index.html`, plain HTML, CSS and
  JavaScript, no build step). Each rule kind is read in Go: `rules.go`, `todos.go`, `listen.go`, `sources.go`, `server.go`,
  `homeassistant.go`.

## Contributing

Bug reports and ideas are welcome as [issues](https://github.com/friction888/plate/issues). For a pull request,
open an issue first; by sending one you agree that your change can be released under the GPL and under other
licences the author offers.

## Licence

Copyright (C) 2026 Pierre Björklund. Plate is free software under the
[GNU General Public License version 3](LICENSE): you may use, study, share and change it, and if you share a
changed version, it must stay under the GPL with its source. Versions 1.0.0 and 1.0.1 were released under the
PolyForm Noncommercial License 1.0.0.

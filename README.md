# Plate

A to-do board for what waits on **you**. Plate gathers the things only you can do (listen, decide, try, give an
OK) from your projects, music, photos, websites and home by itself, next to the tasks you type in, on one board:
zones like Today and This week above a grid of cards coloured by area.

![The board: zones on top, the Inbox below, areas and actions in the sidebar](docs/board.png)

## What it does

- **Your own tasks**, each with an area (Home, Work, Music…), an action (Listen, Decide, Try, Do, Read), notes, a
  due date, steps, links, a picture, a time estimate and a repeat. Drag them into zones and into any order; cards
  glide when they move. Zones can pull in tasks that are due soon.
- **Tasks that find themselves** (each is optional, set up under Settings → Sources):
  - **Your to-dos in projects:** lines under `## <your name>` in each project's `TODO.md`. Ticking the card ticks
    the line (`- [x]`). Handy when AI agents work in your repos: they write what they need from you there.
  - **Unheard mixdowns:** the newest mixdown of each song in your music folder, playable on the card; a new render
    comes back.
  - **Unedited photos:** photo shoots (folders named with a year) with no "… Edited" folder yet.
  - **Websites down**, or with an HTTPS certificate that runs out within two weeks.
  - **A home server** over SSH: updates or a restart waiting, failed services, containers down, full disks, late
    backups.
  - **Home Assistant:** low or silent batteries, lamps and plugs offline.
  - **Yesterday in a notes folder:** what changed in a git folder yesterday, as one Read card.
- A card's source line opens what it's about: the project's `TODO.md`, the song's REAPER project, the photo folder,
  the website.
- Light and dark theme, four colour themes, card sizes, and pictures that pick themselves (a project's screenshot
  or logo, a shoot's newest photo).
- Export and import all your data, start on login, and notifications when new tasks land.

The first time, a start screen lets you pick your areas and turn on the sources Plate found on your computer.

![The start screen: pick areas, turn on sources](docs/start.png)

## Install

Plate runs on **Linux** (made on KDE Plasma; other desktops should work). It needs WebKitGTK 4.1, which most
distributions have (Arch: `webkit2gtk-4.1`, Debian and Ubuntu: `libwebkit2gtk-4.1-0`).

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
  JavaScript, no build step). Each source is a Go file: `todos.go`, `listen.go`, `sources.go`, `server.go`,
  `homeassistant.go`.

## Licence

Free for personal and other noncommercial use under the
[PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0); see
[LICENSE](LICENSE). Using Plate in or for a business needs a commercial licence: ask the author,
Pierre Björklund.

# Goals: glance first, then drill in

The source of the design canvas at https://claude.ai/artifact/Wjbu77bP1NAaSiAqcqTDBS,
kept here so it outlives the canvas. Each `.dc.html` is one board; `canvas.json` lays them out.

- `Main.dc.html`: the board at a glance. A tile is the title, whose, one figure and one line; a status word only for needs a push or behind; no heading label and no owner colour fill.
- `Goal.dc.html`: one goal opened, where the detail lives.
- `OurYear.dc.html`: a heading (container) opened; the year is just a heading.
- `AddGoal.dc.html`: add a goal as one screen of plain questions with a live tile.
- `Data.dc.html`: what each moment asks and where each part comes from.

Generic on purpose: a family overlays its own plan. It proposes replacing the tile anatomy and the
new-goal form in `05-widgets-and-boards.md`; that rewrite waits on the owner. Open work is tracked in
the issue named in the commit that added this folder.

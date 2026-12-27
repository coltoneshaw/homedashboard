import type { ReactNode } from 'react';
import type { BoardTile } from './schedule';
import type { Placement, Widget } from './widget';

interface TileNamesProperties {
  /**
  The tiles on the board.
  */
  items: readonly Placement[];
  widgets: (id: string) => Widget | undefined;
  /**
  Given every tile with the name a parent knows it by.
  */
  children: (tiles: BoardTile[]) => ReactNode;
}

interface LevelProperties extends TileNamesProperties {
  rest: readonly Widget[];
  labels: ReadonlyMap<string, string>;
}

/**
Reads one widget's choices (a hook), then hands on to the next widget.
*/
function Level({ items, widgets, rest, labels, children }: LevelProperties) {
  const [widget, ...others] = rest;
  const next = new Map(labels);
  const choices = widget?.useChoices() ?? [];
  for (const choice of choices) next.set(`${widget?.id}|${choice.id}`, choice.label);
  if (others.length > 0)
    return (
      <Level key={others[0]?.id} items={items} widgets={widgets} rest={others} labels={next}>
        {children}
      </Level>
    );
  return children(
    items.map((placement) => ({
      id: placement.id,
      name:
        next.get(`${placement.widget}|${placement.id}`) ??
        widgets(placement.widget)?.name ??
        placement.id,
      ...(placement.schedule && { schedule: placement.schedule }),
      ...(placement.showWhen && { showWhen: placement.showWhen }),
    })),
  );
}

/**
Each tile of a board by its own name: a person's tile by the person, a goal
by the goal, not by the widget that draws them all. A widget's choices are a
hook, so each widget on the board is read in a component of its own.
*/
export function TileNames({ items, widgets, children }: TileNamesProperties) {
  const used = [
    ...new Set(items.map((placement) => widgets(placement.widget)).filter((w) => w !== undefined)),
  ];
  if (used.length === 0) return children([]);
  return (
    // Keyed by its widget, so a level never runs another widget's hook.
    <Level key={used[0]?.id} items={items} widgets={widgets} rest={used} labels={new Map()}>
      {children}
    </Level>
  );
}

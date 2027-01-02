import type { BoardGrid, BoardItem, Project } from '@/lib/wire';

/**
The small tile one kind of project adds under its countdown, by the template's
key. A template a parent saved has no key and adds none: the countdown then
takes the column's two rows. Each goes on a board once, so the server takes it
only under its widget's name.
*/
const EXTRA: Readonly<Record<string, (project: Project) => BoardItem>> = {
  hosting: (project) => ({
    id: 'meals.tonight',
    widget: 'meals.tonight',
    size: '1x1',
    settings: { day: project.day },
  }),
  trip: () => ({ id: 'calendar.weather', widget: 'calendar.weather', size: '1x1' }),
};

/**
The tiles a new project's board starts with, filling the wall's three rows: its
list of tasks down the left, everyone's day down the right, and between them a
countdown to the day, what the project's kind adds and the template's notes, one
under the other. The last tile in the middle grows into what is missing, so
there is never a hole. A project with no day starts with only its list and the
notes, the list taking the whole width the notes leave: the countdown, the day
and the kind's tile would only show today. Setting a day later adds nothing; a
parent arranges the rest.
*/
export function projectTiles(project: Project, notes: readonly string[] = []): BoardItem[] {
  const day = project.day;
  // The tasks list leads; a list's widget with no list reads 0 as none chosen.
  const listId = (project.lists.find((list) => list.isTasks) ?? project.lists[0])?.listId ?? 0;
  const note: BoardItem | undefined =
    notes.length > 0
      ? {
          id: 'basics.note:1',
          widget: 'basics.note',
          size: '2x3',
          settings: { title: 'Remember', words: notes.join('\n') },
        }
      : undefined;
  if (day === undefined)
    return [
      {
        id: 'lists.list:1',
        widget: 'lists.list',
        size: note ? '4x3' : '6x3',
        settings: { listId },
      },
      ...(note ? [note] : []),
    ];
  const extra = EXTRA[project.templateKey ?? '']?.(project);
  const middle: BoardItem[] = [
    {
      id: 'basics.countdown:1',
      widget: 'basics.countdown',
      size: '1x1',
      settings: { title: project.name, day },
    },
    ...(extra ? [extra] : []),
    ...(note ? [note] : []),
  ];
  const sized = middle.map((tile, at) =>
    at === middle.length - 1 ? { ...tile, size: `1x${String(4 - middle.length)}` } : tile,
  );
  const [first, ...rest] = sized;
  return [
    {
      id: 'lists.list:1',
      widget: 'lists.list',
      size: '3x3',
      settings: { listId },
    },
    ...(first ? [first] : []),
    {
      id: 'calendar.day',
      widget: 'calendar.day',
      size: '2x3',
      settings: { people: project.personIds, day },
    },
    ...rest,
  ];
}

/**
The id of the tile that shows one of a project's lists beyond its first.
*/
const listTileId = (listId: number) => `lists.list:l${String(listId)}`;

/**
The grid a board without one of its own stands on: six across, three down.
*/
const WALL = { across: 6, down: 3 } as const;

/**
The sizes a list tile comes in, as the lists widget offers them
(modules/lists/widgets.ts). A tile changed here stays one of them, so Arrange
can still step it bigger or smaller.
*/
const LIST_SIZES: ReadonlySet<string> = new Set([
  '2x3',
  '2x2',
  '3x2',
  '3x3',
  '4x2',
  '6x2',
  '4x3',
  '6x3',
]);

const sizeOf = (across: number, down: number) => `${String(across)}x${String(down)}`;

const cellsOf = (size: string) => {
  const [across = 0, down = 0] = size.split('x').map(Number);
  return { across, down, cells: across * down };
};

/**
A board's tiles with a column for a new list. A board with a free column on its
grid takes it at the end. A full board makes room on its first page: the widest list tile,
four across or more, gives two columns up and the new list stands beside it, so
the rows stay whole and nothing waits alone on a second page. A board with no
list to narrow takes the column at the end, and a parent arranges it. The new
tile is as tall as the list it stands beside, otherwise three down, never
taller than the grid.
*/
export function withListTile(
  items: readonly BoardItem[],
  listId: number,
  grid: BoardGrid = WALL,
): BoardItem[] {
  const id = listTileId(listId);
  if (items.some((item) => item.id === id)) return [...items];
  const tall = Math.min(3, grid.down);
  const used = items.reduce((sum, item) => sum + cellsOf(item.size).cells, 0);
  const widest = items
    .filter((item) => {
      const { across, down } = cellsOf(item.size);
      return (
        item.widget === 'lists.list' &&
        across >= 4 &&
        down <= grid.down &&
        LIST_SIZES.has(sizeOf(across - 2, down))
      );
    })
    .toSorted((a, b) => cellsOf(b.size).across - cellsOf(a.size).across)[0];
  const atEnd: BoardItem = {
    id,
    widget: 'lists.list',
    size: sizeOf(2, tall),
    settings: { listId },
  };
  if (widest === undefined || used + 2 * tall <= grid.across * grid.down) return [...items, atEnd];
  const { across, down } = cellsOf(widest.size);
  const beside = { ...atEnd, size: sizeOf(2, down) };
  return items.flatMap((item) =>
    item === widest ? [{ ...item, size: sizeOf(across - 2, down) }, beside] : [item],
  );
}

/**
A board's tiles without any that show a list that was put away. The list tile
just before one that leaves, as tall as it, takes its columns back when that
makes a size a list tile comes in and fits the grid, so a list narrowed to
make room is whole again and the row keeps no gap.
*/
export function withoutListTile(
  items: readonly BoardItem[],
  listId: number,
  grid: BoardGrid = WALL,
): BoardItem[] {
  const isLeaving = (item: BoardItem | undefined) =>
    item?.widget === 'lists.list' && listIdOf(item) === listId;
  return items
    .filter((item) => !isLeaving(item))
    .map((item) => {
      const next = items[items.indexOf(item) + 1];
      if (next === undefined || item.widget !== 'lists.list' || !isLeaving(next)) return item;
      const mine = cellsOf(item.size);
      const its = cellsOf(next.size);
      const across = mine.across + its.across;
      const size = sizeOf(across, mine.down);
      return mine.down === its.down && across <= grid.across && LIST_SIZES.has(size)
        ? { ...item, size }
        : item;
    });
}

const listIdOf = (item: BoardItem): number | undefined => {
  const settings = item.settings;
  if (typeof settings !== 'object' || settings === null || !('listId' in settings))
    return undefined;
  return typeof settings.listId === 'number' ? settings.listId : undefined;
};

const GOAL = 'goals.goal';
const BUDGET = 'money.linked';

/**
A tile a project links to: a goal (goals.goal) or a Money category
(money.linked), with the id that keeps it on the board once.
*/
interface LinkedTile {
  id: string;
  widget: string;
  settings: unknown;
}

/**
The tile that shows a goal linked to a project, as the goals module places it
(modules/goals/goalsBoard.ts).
*/
export const goalLink = (seriesId: number): LinkedTile => ({
  id: `${GOAL}:${String(seriesId)}`,
  widget: GOAL,
  settings: { seriesId },
});

/**
The tile that shows the Money category linked to a project: the budget app's
own id.
*/
export const budgetLink = (reference: string): LinkedTile => ({
  id: `${BUDGET}:${reference}`,
  widget: BUDGET,
  settings: { ref: reference },
});

/**
The tile that shows who is coming to a project (projects.coming), by the
project's board key.
*/
export const comingLink = (boardKey: string): LinkedTile => ({
  id: 'projects.coming',
  widget: 'projects.coming',
  settings: { boardKey },
});

/**
The sizes each widget offers, by its name, from the registry.
*/
type SizesOf = (widget: string) => readonly string[];

/**
A board's tiles with a linked tile. A board with room on its grid takes it at
the end, two across and one down. A full board makes room: the last tile that
can step one row shorter does, and the linked tile takes the row it gives, as
wide as it, so the rows stay whole. A tile other than a list gives first, so
no list loses rows while a note can give one. A board with nothing to shorten
takes it at the end, at its biggest two across, and a parent arranges it.
*/
export function withLinkedTile(
  items: readonly BoardItem[],
  link: LinkedTile,
  sizesOf: SizesOf,
  grid: BoardGrid = WALL,
): BoardItem[] {
  if (items.some((item) => item.id === link.id)) return [...items];
  const tile = (size: string): BoardItem => ({ ...link, size });
  const used = items.reduce((sum, item) => sum + cellsOf(item.size).cells, 0);
  if (used + 2 <= grid.across * grid.down) return [...items, tile('2x1')];
  const canGive = (item: BoardItem) => {
    const { across, down } = cellsOf(item.size);
    return (
      down >= 2 &&
      sizesOf(link.widget).includes(sizeOf(across, 1)) &&
      sizesOf(item.widget).includes(sizeOf(across, down - 1))
    );
  };
  const last = items.toReversed();
  const giver =
    last.find((item) => item.widget !== 'lists.list' && canGive(item)) ??
    last.find((item) => canGive(item));
  if (giver === undefined)
    return [...items, tile(sizesOf(link.widget).includes('2x2') ? '2x2' : '2x1')];
  const { across, down } = cellsOf(giver.size);
  return items.flatMap((item) =>
    item === giver
      ? [{ ...item, size: sizeOf(across, down - 1) }, tile(sizeOf(across, 1))]
      : [item],
  );
}

/**
A board's tiles without a linked tile, by its id. The tile just before it
takes its rows back when it is as wide, still fits the grid and offers that
size.
*/
export function withoutLinkedTile(
  items: readonly BoardItem[],
  id: string,
  sizesOf: SizesOf,
  grid: BoardGrid = WALL,
): BoardItem[] {
  const at = items.findIndex((item) => item.id === id);
  const leaving = items[at];
  if (leaving === undefined) return [...items];
  const before = items[at - 1];
  const its = cellsOf(leaving.size);
  return items
    .filter((item) => item !== leaving)
    .map((item) => {
      if (item !== before) return item;
      const mine = cellsOf(item.size);
      const size = sizeOf(mine.across, mine.down + its.down);
      return mine.across === its.across &&
        mine.down + its.down <= grid.down &&
        sizesOf(item.widget).includes(size)
        ? { ...item, size }
        : item;
    });
}

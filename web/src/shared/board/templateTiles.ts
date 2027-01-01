import type { BoardItem, Project, TemplateTile } from '@/lib/wire';

/**
The tiles a project made from a saved template starts with: the template's own,
each setting it kept from the old project taken from the new one. A list tile
follows its list by place, so it shows the new project's list at that place,
or none chosen when the project has no list there. A tile of a widget the
screen does not have is left out. A widget that goes on a board more than once
is numbered; any other goes on under its own name, as the server asks.
*/
export function templateTiles(
  tiles: readonly TemplateTile[],
  project: Project,
  widgetOf: (id: string) => { isRepeatable: boolean } | undefined,
): BoardItem[] {
  type Filled = NonNullable<TemplateTile['fromProject']>[number];
  const counts = new Map<string, number>();
  const own = (key: Filled, tile: TemplateTile): unknown => {
    switch (key) {
      case 'listId': {
        return project.lists[tile.listAt ?? 0]?.listId ?? 0;
      }
      case 'boardKey': {
        return project.boardKey;
      }
      case 'day': {
        return project.day;
      }
      case 'people': {
        return project.personIds;
      }
      case 'title': {
        return project.name;
      }
    }
  };
  return tiles.flatMap((tile): BoardItem[] => {
    const widget = widgetOf(tile.widget);
    if (widget === undefined) return [];
    const count = (counts.get(tile.widget) ?? 0) + 1;
    counts.set(tile.widget, count);
    const kept =
      typeof tile.settings === 'object' && tile.settings !== null ? tile.settings : undefined;
    const filled = (tile.fromProject ?? [])
      .map((key) => [key, own(key, tile)] as const)
      .filter(([, value]) => value !== undefined);
    const settings =
      kept === undefined && filled.length === 0
        ? undefined
        : { ...kept, ...Object.fromEntries(filled) };
    return [
      {
        id: widget.isRepeatable ? `${tile.widget}:${count}` : tile.widget,
        widget: tile.widget,
        size: tile.size,
        ...(tile.isRowStart === true && { isRowStart: true }),
        ...(settings !== undefined && { settings }),
      },
    ];
  });
}

import type { BoardItem, Project } from '@/lib/wire';

/**
The tiles one kind of project adds beside the two every project starts with,
by the template's key. A template a parent saved has no key and adds none.
Each goes on a board once, so the server takes it only under its widget's name.
*/
const EXTRA: Readonly<Record<string, readonly Omit<BoardItem, 'id'>[]>> = {
  hosting: [{ widget: 'meals.tonight', size: '2x1' }],
  moving: [{ widget: 'calendar.month', size: '4x2' }],
  trip: [{ widget: 'calendar.weather', size: '2x1' }],
};

/**
The tiles a new project's board starts with: a countdown to its day, its list
of tasks, and what its kind of project adds. A parent arranges the rest.
*/
export function projectTiles(project: Project): BoardItem[] {
  const extra = EXTRA[project.templateKey ?? ''] ?? [];
  return [
    {
      id: 'basics.countdown:1',
      widget: 'basics.countdown',
      size: '2x1',
      settings: { title: project.name, day: project.day },
    },
    {
      id: 'lists.list:1',
      widget: 'lists.list',
      size: '4x2',
      settings: { listId: project.listId },
    },
    ...extra.map((tile) => ({ ...tile, id: tile.widget })),
  ];
}

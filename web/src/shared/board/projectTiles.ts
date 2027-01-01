import type { BoardItem, Project } from '@/lib/wire';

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
under the other. A project with no day has no countdown. The last tile in the
middle grows into what is missing, so there is never a hole; with nothing in the
middle, the day takes its room. A parent arranges the rest.
*/
export function projectTiles(project: Project, notes: readonly string[] = []): BoardItem[] {
  const day = project.day;
  const extra = EXTRA[project.templateKey ?? '']?.(project);
  const middle: BoardItem[] = [
    ...(day === undefined
      ? []
      : [
          {
            id: 'basics.countdown:1',
            widget: 'basics.countdown',
            size: '1x1',
            settings: { title: project.name, day },
          },
        ]),
    ...(extra ? [extra] : []),
    ...(notes.length > 0
      ? [
          {
            id: 'basics.note:1',
            widget: 'basics.note',
            size: '1x1',
            settings: { title: 'Remember', words: notes.join('\n') },
          },
        ]
      : []),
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
      settings: { listId: project.listId },
    },
    ...(first ? [first] : []),
    {
      id: 'calendar.day',
      widget: 'calendar.day',
      size: middle.length === 0 ? '3x3' : '2x3',
      settings: { people: project.personIds, ...(day !== undefined && { day }) },
    },
    ...rest,
  ];
}

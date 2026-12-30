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
list of tasks down the left, everyone's day on the day down the right, and
between them a countdown to the day, what the project's kind adds and the
template's notes, one under the other. Until there are notes the tile above
takes their place, so there is never a hole. A parent arranges the rest.
*/
export function projectTiles(project: Project, notes: readonly string[] = []): BoardItem[] {
  const extra = EXTRA[project.templateKey ?? '']?.(project);
  const hasNotes = notes.length > 0;
  // The middle column is three rows: the countdown, then the extra, then the notes; the last one there grows into what is missing.
  const middle = 1 + (extra ? 1 : 0) + (hasNotes ? 1 : 0);
  const tall = String(4 - middle);
  return [
    {
      id: 'lists.list:1',
      widget: 'lists.list',
      size: '3x3',
      settings: { listId: project.listId },
    },
    {
      id: 'basics.countdown:1',
      widget: 'basics.countdown',
      size: extra || hasNotes ? '1x1' : '1x3',
      settings: { title: project.name, day: project.day },
    },
    {
      id: 'calendar.day',
      widget: 'calendar.day',
      size: '2x3',
      settings: { people: project.personIds, day: project.day },
    },
    ...(extra ? [{ ...extra, size: hasNotes ? '1x1' : `1x${tall}` }] : []),
    ...(hasNotes
      ? [
          {
            id: 'basics.note:1',
            widget: 'basics.note',
            size: extra ? '1x1' : `1x${tall}`,
            settings: { title: 'Remember', words: notes.join('\n') },
          },
        ]
      : []),
  ];
}

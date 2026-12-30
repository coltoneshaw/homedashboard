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
The tiles a new project's board starts with, in two whole rows of the wall: its
list of tasks, a countdown to its day with what its kind adds under it, and
everyone's day on the day. The template's notes, when it has any, are a third
row under them, and the day grows to meet it. A parent arranges the rest.
*/
export function projectTiles(project: Project, notes: readonly string[] = []): BoardItem[] {
  const extra = EXTRA[project.templateKey ?? '']?.(project);
  const hasNotes = notes.length > 0;
  return [
    {
      id: 'lists.list:1',
      widget: 'lists.list',
      size: '3x2',
      settings: { listId: project.listId },
    },
    {
      id: 'basics.countdown:1',
      widget: 'basics.countdown',
      size: extra ? '1x1' : '1x2',
      settings: { title: project.name, day: project.day },
    },
    {
      id: 'calendar.day',
      widget: 'calendar.day',
      size: hasNotes ? '2x3' : '2x2',
      settings: { people: project.personIds, day: project.day },
    },
    ...(extra ? [extra] : []),
    ...(hasNotes
      ? [
          {
            id: 'basics.note:1',
            widget: 'basics.note',
            size: '4x1',
            settings: { title: 'Remember', words: notes.join('\n') },
          },
        ]
      : []),
  ];
}

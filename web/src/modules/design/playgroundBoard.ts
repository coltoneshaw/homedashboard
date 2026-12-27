import type { BoardSubject, Placement } from '@/shared/board';

/**
The made-up thing the playground is a board for. Nothing in it is a draft
of a real widget: it is there to show every board part together.
*/
export const thing: BoardSubject = { kind: 'design.thing', id: '1' };

/**
The board for one made-up thing, under `<module>.<kind>.<id>`.
*/
export const thingBoard = (id: string) => `design.thing.${id}`;

/**
The board every made-up thing starts from until it is arranged on its own.
*/
export const thingTemplate = 'design.thing.template';

/**
The thing's own tile: it is always on the thing's board, and it opens the
thing as a board in a sheet.
*/
export const about: Placement = { id: 'design.about', widget: 'design.about', size: '2x1' };

/**
What the thing's board starts with, until it is arranged and while no
template is stored: its own tile, one of each tile a parent fills in, and
one of each made-up widget. Together they take seventeen of the eighteen
cells of six by three, so whoever may arrange it sees the "Add a widget"
square in the last.
*/
export const thingDefaults: readonly Placement[] = [
  about,
  {
    id: 'basics.note:1',
    widget: 'basics.note',
    size: '2x1',
    settings: {
      title: 'Try it',
      words: 'Press Arrange.\nAdd a widget, then set it from the sliders on its handle.',
      emphasis: 'normal',
    },
  },
  {
    id: 'basics.countdown:1',
    widget: 'basics.countdown',
    size: '1x1',
    settings: { title: 'the camping trip', day: '2027-06-14' },
  },
  {
    id: 'basics.number:1',
    widget: 'basics.number',
    size: '1x1',
    settings: { title: 'Books', value: 12, caption: 'read this year' },
  },
  {
    id: 'basics.progress:1',
    widget: 'basics.progress',
    size: '1x1',
    settings: { title: 'Swimming lessons', done: 6, of: 10, drawing: 'ring' },
  },
  { id: 'design.list', widget: 'design.list', size: '2x3' },
  { id: 'design.counts', widget: 'design.counts', size: '2x1' },
  { id: 'design.who', widget: 'design.who', size: '1x1' },
  { id: 'design.needs', widget: 'design.needs', size: '1x1' },
];

/**
Six across and three down, the grid the wall is assumed to start on.
*/
export const thingGrid = { across: 6, down: 3 };

/**
The tiles the thing's board keeps: its own tile cannot be taken off it.
*/
export const thingKeeps: readonly Placement[] = [about];

/**
What the thing's board suggests: three tiles, the first of which it
already has, so the gallery offers the other two.
*/
export const thingSuggests: readonly Placement[] = [
  { id: 'design.counts', widget: 'design.counts', size: '2x1' },
  {
    id: 'basics.note:pack',
    widget: 'basics.note',
    size: '2x1',
    settings: {
      title: 'Pack',
      words: 'The tent, the stove, four sleeping bags.',
      emphasis: 'normal',
    },
  },
  {
    id: 'basics.number:nights',
    widget: 'basics.number',
    size: '1x1',
    settings: { title: 'Nights', value: 3, caption: 'under canvas' },
  },
];

/**
What arranging offers for the template: "Use this layout for every trip",
which saves the tiles less the thing's own, and "Back to the starting layout".
*/
export const thingTemplateActions = {
  label: 'trip',
  strip: (items: readonly Placement[]) => items.filter((each) => each.widget !== about.widget),
};

import { BoardPage } from '@/shared/board';
import type { Placement } from '@/shared/board';

/**
What the playground starts with: one of each tile a parent fills in, set
the way a family might.
*/
const defaults: readonly Placement[] = [
  {
    id: 'basics.note:1',
    widget: 'basics.note',
    size: '2x1',
    settings: {
      title: 'Try it',
      words: 'Press Arrange.\nAdd a tile, then set it from the sliders on its handle.',
      look: 'lead',
    },
  },
  {
    id: 'basics.countdown:1',
    widget: 'basics.countdown',
    size: '2x1',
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
];

/**
A board to try widgets on: every tile there is can be added, moved, given
any shape it allows and set, without touching a screen the family uses. It
is on a grid of squares, six across and three down to start with, and the
size of that grid is changed while arranging like anything else.
*/
export function PlaygroundPage() {
  return <BoardPage board="design.widgets" defaults={defaults} grid={{ across: 6, down: 3 }} />;
}

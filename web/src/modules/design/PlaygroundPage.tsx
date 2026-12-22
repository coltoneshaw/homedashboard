import { BoardPage } from '@/shared/board';
import {
  thing,
  thingBoard,
  thingDefaults,
  thingGrid,
  thingKeeps,
  thingSuggests,
  thingTemplate,
  thingTemplateActions,
} from './playgroundBoard';

/**
A board to try widgets on: every tile there is can be added, moved, given
any shape it allows and set, without touching a screen the family uses. It
is the board for one made-up thing, "The camping trip", so every board part
is on it together: the thing's own tile, which it keeps and which opens the
thing as a board in a sheet; what it suggests; the template it starts from;
a list that scrolls, counts and figures the eye hides, a tile that needs
Money on and a button that asks who it is. It is on a grid of squares, six
across and three down to start with, and the size of that grid is changed
while arranging like anything else.
*/
export function PlaygroundPage() {
  return (
    <BoardPage
      board={thingBoard(thing.id)}
      subject={thing}
      defaults={thingDefaults}
      keeps={thingKeeps}
      suggests={thingSuggests}
      startsFrom={thingTemplate}
      template={thingTemplateActions}
      grid={thingGrid}
    />
  );
}

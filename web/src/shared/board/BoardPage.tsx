import { useState } from 'react';
import type { ComponentProps, ReactNode } from 'react';
import { Callout } from '@/shared/ds';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import type { BoardGrid } from './boardStore';
import { Page } from './Page';
import { useRegistry } from './registry';
import { isOn } from './schedule';
import { useNow } from './useNow';
import type { Placement } from './widget';

type PageFrame = Omit<ComponentProps<typeof Page>, 'children' | 'header'>;

interface BoardPageProperties extends PageFrame {
  /**
  The board's key: what its arrangement is saved under. A module's first
  board is its id; one person's is "me.3".
  */
  board: string;
  /**
  The tiles it starts with, until a parent arranges it.
  */
  defaults: readonly Placement[];
  /**
  The person the board is for, passed to every widget on it.
  */
  personId?: number;
  /**
  The grid of squares the board starts on: so many cells across the screen
  and so many down. A parent changes it while arranging. Left out, the
  board starts with none and its rows share the height of the screen.
  */
  grid?: BoardGrid;
  /**
  True for a board that is the parents' own: while arranging, it is offered
  the tiles that are for the parents alone.
  */
  isParentsBoard?: boolean;
  /**
  A header of the page's own in place of the title bar, given the Arrange
  button to put in it: Today's clock.
  */
  header?: (arrange: ReactNode) => ReactNode;
  /**
  Anything the page keeps beside its board: a dialog one of its buttons opens.
  */
  children?: ReactNode;
}

/**
A page that is a board, which is what a module's first page nearly always
is: the page's frame, the tiles the family arranged (or the ones it starts
with), and the Arrange button behind a parent's PIN. A page gives its key
and its starting tiles and nothing else. Who may open the page is not its
business: a page a reader may not see is not in the router they are given.
A page that needs more than a board (a layout that follows something)
composes `Page`, `Board` and `useBoardLayout` itself, as Goals does.
*/
export function BoardPage({
  board,
  defaults,
  personId,
  isParentsBoard = false,
  grid,
  header,
  actions,
  children,
  ...frame
}: BoardPageProperties) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout(board, { defaults, ...(grid && { grid }) });
  const now = useNow();
  const { samples } = useRegistry();
  // A page that carries a tile drawing seeded rows says they are sample.
  const isSampleHere =
    frame.isSample === true || layout.items.some((each) => samples.has(each.widget));
  // Someone who may no longer arrange (a parent who signed out) is not left arranging.
  const isArrangingNow = isArranging && layout.canArrange;
  // A whole board whose times are off is not on the wall, though a parent can still arrange it.
  const isOff = !isArrangingNow && !isOn(layout.schedule, now.today, now.minutes);
  const arrange = (
    <ArrangeButton
      isArranging={isArrangingNow}
      onChange={setIsArranging}
      layout={layout}
      isParentsBoard={isParentsBoard}
      {...(personId === undefined ? {} : { personId })}
    />
  );
  return (
    <Page
      {...frame}
      isSample={isSampleHere}
      {...(header
        ? { header: header(arrange) }
        : {
            actions: (
              <>
                {actions}
                {arrange}
              </>
            ),
          })}
    >
      {isOff ? (
        <Callout kind="info" title="This view is off at this hour">
          It shows again at its set times.
        </Callout>
      ) : (
        <Board
          layout={layout}
          isArranging={isArrangingNow}
          rows="fit"
          columns={{ base: 1, sm: 2, lg: 6 }}
          {...(personId === undefined ? {} : { personId })}
        />
      )}
      {children}
    </Page>
  );
}

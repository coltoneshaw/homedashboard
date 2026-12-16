import { useState } from 'react';
import type { ComponentProps, ReactNode } from 'react';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import type { BoardGrid } from './boardStore';
import { Page } from './Page';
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
  Leave out the Arrange button: a kid's own page.
  */
  isFixed?: boolean;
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
and its starting tiles and nothing else. A page that needs more than a board
(a gate in front of it, a layout that follows something) composes `Page`,
`Board` and `useBoardLayout` itself, as Money and Goals do.
*/
export function BoardPage({
  board,
  defaults,
  personId,
  isFixed = false,
  grid,
  header,
  actions,
  children,
  ...frame
}: BoardPageProperties) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout(board, { defaults, ...(grid && { grid }) });
  const arrange = isFixed ? null : (
    <ArrangeButton
      isArranging={isArranging}
      onChange={setIsArranging}
      layout={layout}
      {...(personId === undefined ? {} : { personId })}
    />
  );
  return (
    <Page
      {...frame}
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
      <Board
        layout={layout}
        isArranging={isArranging}
        rows="fit"
        columns={{ base: 1, sm: 2, lg: 6 }}
        {...(personId === undefined ? {} : { personId })}
      />
      {children}
    </Page>
  );
}

import { useState } from 'react';
import type { ComponentProps, ReactNode } from 'react';
import { Callout, Text } from '@/shared/ds';
import { ArrangeButton } from './ArrangeButton';
import type { BoardTemplate } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import type { BoardGrid } from './boardStore';
import { subjectOf } from './frame';
import type { BoardSubject } from './frame';
import { NotFound } from './NotFound';
import { Page } from './Page';
import { notFittingYet } from './notFittingYet';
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
  The one thing the board is for, passed to every widget on it. Its key
  then names the thing too: `<module>.<kind>.<id>`.
  */
  subject?: BoardSubject;
  /**
  The person the board is for: short for a subject of kind 'person'.
  */
  personId?: number;
  /**
  The grid of squares the board starts on: so many cells across the screen
  and so many down. A parent changes it while arranging. Left out, the
  board starts with none and its rows share the height of the screen.
  */
  grid?: BoardGrid;
  /**
  Tiles the board always carries. They can be moved and resized, and a
  parent cannot take one off it; one a stored arrangement lacks is put first.
  */
  keeps?: readonly Placement[];
  /**
  The key of the board this one starts from: until it is arranged on its
  own, it shows that board's stored arrangement before its `defaults`.
  */
  startsFrom?: string;
  /**
  Puts this board's own thing into the tiles it starts from.
  */
  rewrite?: (template: readonly Placement[]) => readonly Placement[];
  /**
  How arranging offers the board it starts from: "Use this layout for every
  {label}", saving its tiles less what `strip` takes out, and "Back to the
  starting layout". Needs `startsFrom`.
  */
  template?: Omit<BoardTemplate, 'key'>;
  /**
  True for a board that is the parents' own: while arranging, it is offered
  the tiles that are for the parents alone.
  */
  isParentsBoard?: boolean;
  /**
  Tiles the page thinks belong on this board, with their settings and
  sizes: the first group of the gallery, less any already on it.
  */
  suggests?: readonly Placement[];
  /**
  The page's say that nobody arranges this board, whatever the server
  answers: a thing that has been put away. No Arrange and no "Add a widget".
  */
  isFixed?: boolean;
  /**
  The page opens already arranging: a board just made, with nothing on it.
  */
  startsArranging?: boolean;
  /**
  The board fits its window: its rows share the room between the header and
  the dock, and a board that does not all fit is pages of whole rows with
  dots at its right edge. On by default; a page turns it off only with a
  `// fits off: why` line above (app/boardsFit.test.ts holds every page to it).
  */
  fits?: boolean;
  /**
  A header of the page's own in place of the title bar, given the Arrange
  button to put in it: Today's clock.
  */
  header?: (arrange: ReactNode, isArranging: boolean) => ReactNode;
  /**
  Anything the page keeps beside its board: a dialog one of its buttons opens.
  */
  children?: ReactNode;
}

/**
A page that is a board, which is what a module's first page nearly always
is: the page's frame, the tiles the family arranged (or the ones it starts
with), the Arrange button and the "Add a widget" square for whoever may
arrange it. A page gives its key
and its starting tiles and nothing else. Who may open the page is not its
business: a page a reader may not see is not in the router they are given.
A page that needs more than a board (a layout that follows something)
composes `Page`, `Board` and `useBoardLayout` itself, as Goals does.
*/
export function BoardPage({
  board,
  defaults,
  subject,
  personId,
  isParentsBoard = false,
  suggests,
  isFixed = false,
  startsArranging = false,
  fits = true,
  grid,
  keeps,
  startsFrom,
  rewrite,
  template,
  header,
  actions,
  tools,
  children,
  ...frame
}: BoardPageProperties) {
  const [isArranging, setIsArranging] = useState(startsArranging);
  const about = subjectOf(subject, personId);
  const layout = useBoardLayout(board, {
    defaults,
    ...(grid && { grid }),
    ...(keeps && { keeps }),
    ...(startsFrom !== undefined && { startsFrom }),
    ...(rewrite && { rewrite }),
  });
  // Someone who may no longer arrange (a parent who signed out) is not left arranging.
  const isArrangingNow = isArranging && layout.canArrange && !isFixed;
  const now = useNow();
  // A whole board whose times are off is not on the wall, though a parent can still arrange it.
  const isOff = !isArrangingNow && !isOn(layout.schedule, now.today, now.minutes);
  // A locked page says why it cannot be arranged, where Arrange would be. A parent can still arrange it.
  const isLockedForMe = layout.isLocked && !layout.canArrange;
  let arrange: ReactNode = null;
  if (!isFixed) {
    arrange = isLockedForMe ? (
      <Text size="sm" tone="quiet">
        Locked by a parent
      </Text>
    ) : (
      <ArrangeButton
        isArranging={isArrangingNow}
        onChange={setIsArranging}
        layout={layout}
        isParentsBoard={isParentsBoard}
        {...(about && { subject: about })}
        {...(suggests && { suggests })}
        {...(startsFrom !== undefined &&
          template && { template: { key: startsFrom, ...template } })}
      />
    );
  }
  // A board the server does not send this reader is no page of theirs.
  if (layout.isNotFound) {
    return (
      <Page {...frame}>
        <NotFound />
      </Page>
    );
  }
  return (
    <Page
      {...frame}
      {...(header
        ? { header: header(arrange, isArrangingNow) }
        : {
            // Arrange folds into More with the screen's controls; Done, while arranging, stays.
            actions: (
              <>
                {actions}
                {isArrangingNow ? arrange : null}
              </>
            ),
            tools: (
              <>
                {tools}
                {isArrangingNow ? null : arrange}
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
          fits={fits && notFittingYet[board] === undefined}
          isArranging={isArrangingNow}
          rows="fit"
          most={6}
          isParentsBoard={isParentsBoard}
          isFixed={isFixed}
          {...(about && { subject: about })}
          {...(suggests && { suggests })}
        />
      )}
      {children}
    </Page>
  );
}

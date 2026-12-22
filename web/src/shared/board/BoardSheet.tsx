import { useState } from 'react';
import type { ReactNode } from 'react';
import { Sheet } from '@/shared/ds';
import { ArrangeButton } from './ArrangeButton';
import type { BoardTemplate } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import type { BoardGrid } from './boardStore';
import type { BoardSubject } from './frame';
import type { Placement } from './widget';

interface BoardSheetProperties {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  /**
  Something before the title, such as the face of whoever owns it.
  */
  lead?: ReactNode;
  /**
  A quiet word after the title.
  */
  aside?: string;
  /**
  The board's key: what its arrangement is saved under. A board for one
  thing names it: `<module>.<kind>.<id>`.
  */
  board: string;
  /**
  The one thing the board is for, passed to every widget on it.
  */
  subject?: BoardSubject;
  /**
  The tiles it starts with, until it is arranged.
  */
  defaults: readonly Placement[];
  /**
  Tiles the board always carries: they can be moved and resized, never taken off.
  */
  keeps?: readonly Placement[];
  /**
  Tiles the sheet thinks belong on this board: the gallery's first group.
  */
  suggests?: readonly Placement[];
  /**
  The key of the board this one starts from, until it is arranged on its own.
  */
  startsFrom?: string;
  /**
  Puts this board's own thing into the tiles it starts from.
  */
  rewrite?: (template: readonly Placement[]) => readonly Placement[];
  /**
  How arranging offers the board it starts from. Needs `startsFrom`.
  */
  template?: Omit<BoardTemplate, 'key'>;
  /**
  The grid of squares the board starts on. Left out, its rows share the
  height of the sheet.
  */
  grid?: BoardGrid;
  /**
  The sheet's say that nobody arranges this board, whatever the server
  answers: a thing that has been put away.
  */
  isFixed?: boolean;
  /**
  Anything the sheet keeps beside its board: a dialog one of its tiles opens.
  */
  children?: ReactNode;
}

/**
A sheet whose body is a board: to a sheet what `BoardPage` is to a page.
A module whose opened thing is worth arranging (a recipe, a trip) gives the
board's key and its starting tiles, and whoever the server says may arrange
it does so inside the sheet, with the gallery and the tile editor over it.
Its board, and the request for it, exist only while the sheet is open, so a
`SheetHost` that keeps every sheet mounted asks for nothing; arranging ends
when the sheet closes.
*/
export function BoardSheet(properties: BoardSheetProperties) {
  return properties.isOpen ? <OpenBoardSheet {...properties} /> : null;
}

function OpenBoardSheet({
  onClose,
  title,
  lead,
  aside,
  board,
  subject,
  defaults,
  keeps,
  suggests,
  startsFrom,
  rewrite,
  template,
  grid,
  isFixed = false,
  children,
}: BoardSheetProperties) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout(board, {
    defaults,
    ...(grid && { grid }),
    ...(keeps && { keeps }),
    ...(startsFrom !== undefined && { startsFrom }),
    ...(rewrite && { rewrite }),
  });
  // Someone who may no longer arrange (a parent who signed out) is not left arranging.
  const isArrangingNow = isArranging && layout.canArrange && !isFixed;
  return (
    <Sheet
      isOpen
      onClose={onClose}
      title={title}
      {...(lead !== undefined && { lead })}
      {...(aside !== undefined && { aside })}
      actions={
        isFixed ? null : (
          <ArrangeButton
            isArranging={isArrangingNow}
            onChange={setIsArranging}
            layout={layout}
            {...(subject && { subject })}
            {...(suggests && { suggests })}
            {...(startsFrom !== undefined &&
              template && { template: { key: startsFrom, ...template } })}
          />
        )
      }
    >
      <Board
        layout={layout}
        isArranging={isArrangingNow}
        rows="fit"
        columns={{ base: 1, sm: 2, lg: 6 }}
        isFixed={isFixed}
        {...(subject && { subject })}
        {...(suggests && { suggests })}
      />
      {children}
    </Sheet>
  );
}

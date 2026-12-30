import { IconLayoutBoard, IconListCheck, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import type { DockItem } from '@/shared/ds';
import { NewBoardDialog } from './NewBoardDialog';
import { NewListDialog } from './NewListDialog';
import { useAskParent } from './useAskParent';
import { useMadeBoards } from './useMadeBoards';
import { useShouldShowParentButtons } from './useShouldShowParentButtons';

/**
How many boards a parent made the dock names; the rest are under More.
*/
const BOARDS_NAMED = 3;

/**
What the dock shows for the boards a parent made: each one the server sent
this reader, the first few named and the rest under More, and for a parent
a New board button at the end. `dialog` is the form it opens; draw it once.
*/
export function useMadeBoardDock(): { items: readonly DockItem[]; dialog: React.ReactNode } {
  const boards = useMadeBoards();
  const isParent = useShouldShowParentButtons();
  const parent = useAskParent();
  const [isOpen, setIsOpen] = useState(false);
  const [isListOpen, setIsListOpen] = useState(false);
  const items: DockItem[] = (boards.data ?? []).map((board, index) => ({
    to: `/boards/${board.key}`,
    label: board.name,
    icon: IconLayoutBoard,
    ...(index >= BOARDS_NAMED && { isMore: true }),
  }));
  if (isParent)
    items.push({
      to: '/new-board',
      label: 'New board',
      icon: IconPlus,
      isMore: true,
      onPress: () => {
        parent.ask(() => {
          setIsOpen(true);
        });
      },
    });
  if (isParent)
    items.push({
      to: '/new-list',
      label: 'New list',
      icon: IconListCheck,
      isMore: true,
      onPress: () => {
        parent.ask(() => {
          setIsListOpen(true);
        });
      },
    });
  return {
    items,
    dialog: (
      <>
        <NewBoardDialog
          opened={isOpen}
          onClose={() => {
            setIsOpen(false);
          }}
        />
        <NewListDialog
          opened={isListOpen}
          onClose={() => {
            setIsListOpen(false);
          }}
        />
        {parent.gate}
      </>
    ),
  };
}

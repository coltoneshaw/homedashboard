import { useState } from 'react';
import type { ListDetail } from '@/lib/wire';
import { OffBoard, useFamily, useNow, useShouldShowParentButtons } from '@/shared/board';
import { ConfirmDialog, FailCallout, PopOut, ThingList } from '@/shared/ds';
import { ListAdder } from './ListAdder';
import { thingOf, totalOf, wordsOf } from './thingOf';
import { useClearItems, useRemoveItem, useTickItem, useUntickItem } from './useLists';

interface ListViewProperties {
  list: ListDetail;
  /**
  The list shows every row and grows its box: a page, or a phone.
  */
  isGrowing: boolean;
  /**
  "+N more" opens the whole list over the board.
  */
  canPopOut: boolean;
  /**
  The list's own page: every name shows whole.
  */
  isPage?: boolean;
}

/**
One list, drawn by the shared list part: a tile on a board, or the whole list
on its page. Anyone who may add adds; each row carries its own quiet trash for
whoever may remove it; a parent clears what is ticked.
*/
export function ListView({ list, isGrowing, canPopOut, isPage = false }: ListViewProperties) {
  const family = useFamily();
  const { today } = useNow();
  const isParent = useShouldShowParentButtons();
  const tick = useTickItem(list.id);
  const untick = useUntickItem(list.id);
  const remove = useRemoveItem(list.id);
  const clear = useClearItems(list.id);
  const [isAdding, setAdding] = useState(false);
  const [isClearing, setClearing] = useState(false);
  const [isOut, setOut] = useState(false);
  const change = (mutation: typeof tick | typeof untick | typeof remove, id: string) => {
    // A second tap before the first is answered sends nothing.
    if (tick.isPending || untick.isPending || remove.isPending) return;
    tick.reset();
    untick.reset();
    remove.reset();
    mutation.mutate(Number(id));
  };
  const items = list.items.map((item) => thingOf(item, family.people, today));
  const words = wordsOf(list);
  const total = totalOf(list);
  const shared = {
    words,
    items,
    ...(total && { total }),
    onToggle: (id: string, isDone: boolean) => {
      change(isDone ? tick : untick, id);
    },
    onRemove: (id: string) => {
      change(remove, id);
    },
  };
  return (
    <>
      <ThingList
        {...shared}
        isGrowing={isGrowing}
        isWhole={isPage}
        {...(list.canAdd && {
          onAdd: () => {
            setAdding(true);
          },
        })}
        {...(isParent &&
          list.ticks && {
            onClear: () => {
              setClearing(true);
            },
          })}
        {...(canPopOut && {
          onOpen: () => {
            setOut(true);
          },
        })}
      />
      <FailCallout error={tick.error ?? untick.error ?? remove.error ?? clear.error} />
      <OffBoard>
        <PopOut
          isOpen={isOut}
          onClose={() => {
            setOut(false);
          }}
          title={list.name}
        >
          <ThingList {...shared} isBare />
        </PopOut>
        <ListAdder
          list={list}
          opened={isAdding}
          onClose={() => {
            setAdding(false);
          }}
        />
        <ConfirmDialog
          opened={isClearing}
          onClose={() => {
            setClearing(false);
          }}
          title="Clear everything that is ticked?"
          confirmLabel="Clear ticked"
          cancelLabel="Keep them"
          onConfirm={() => clear.mutateAsync()}
        >
          <>The ticked rows come off the list.</>
        </ConfirmDialog>
      </OffBoard>
    </>
  );
}

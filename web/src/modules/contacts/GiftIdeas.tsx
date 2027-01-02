import { useMediaQuery } from '@mantine/hooks';
import { useState } from 'react';
import { OffBoard } from '@/shared/board';
import { Dialog, FailCallout, Form, PopOut, ThingList } from '@/shared/ds';
import type { FormField, ThingItem } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { ListDetail } from '@/lib/wire';
import { useAddGift, useGifts, useGiveGift, useRemoveGift, useUngiveGift } from './usePeople';

const WORDS = {
  label: 'Gift ideas',
  noun: 'gift ideas',
  left: (count: number) => `${count} ${count === 1 ? 'idea' : 'ideas'}`,
  none: 'All given',
  countLabel: 'gift ideas to give',
};

function thingOf(item: ListDetail['items'][number]): ThingItem {
  return {
    id: String(item.id),
    name: item.name,
    isDone: item.isDone,
    canRemove: item.canRemove,
    canTick: item.canTick,
    ...(item.doneOn !== undefined && { detail: `Given ${shortDay(item.doneOn)}` }),
  };
}

/**
A person's gift ideas: the list held under them. A tick means given.
*/
export function GiftIdeas({ listId }: { listId: number | undefined }) {
  const gifts = useGifts(listId);
  if (listId === undefined) return <ThingList {...empty} />;
  return (
    <QueryState query={gifts} errorTitle="Could not load gift ideas">
      {(list) => <GiftRows listId={listId} list={list} />}
    </QueryState>
  );
}

// An empty list says nothing in its hint; "All given" is for a list whose ideas are all given.
const empty = { words: { ...WORDS, none: '' }, items: [], onToggle: () => undefined };

function GiftRows({ listId, list }: { listId: number; list: ListDetail }) {
  const give = useGiveGift(listId);
  const ungive = useUngiveGift(listId);
  const remove = useRemoveGift(listId);
  const [isOut, setOut] = useState(false);
  const isStacked = useMediaQuery('(max-width: 62em)');
  const shared = {
    words: list.items.length === 0 ? empty.words : WORDS,
    items: list.items.map((item) => thingOf(item)),
    onToggle: (id: string, isDone: boolean) => {
      if (give.isPending || ungive.isPending || remove.isPending) return;
      (isDone ? give : ungive).mutate(Number(id));
    },
    onRemove: (id: string) => {
      if (give.isPending || ungive.isPending || remove.isPending) return;
      remove.mutate(Number(id));
    },
  };
  return (
    <>
      <FailCallout error={give.error ?? ungive.error ?? remove.error} />
      <ThingList
        {...shared}
        isCountless
        {...(isStacked && { isGrowing: true, isWhole: true })}
        onOpen={() => {
          setOut(true);
        }}
      />
      <OffBoard>
        <PopOut
          isOpen={isOut}
          onClose={() => {
            setOut(false);
          }}
          title="Gift ideas"
        >
          <ThingList {...shared} isBare />
        </PopOut>
      </OffBoard>
    </>
  );
}

interface Draft {
  name: string;
}

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'name', label: 'Gift idea', maxLength: 120 },
];

/**
Adds one gift idea to a person's list.
*/
export function AddGiftDialog({
  id,
  name,
  onClose,
}: {
  id: number;
  name: string;
  onClose: () => void;
}) {
  const add = useAddGift();
  const [draft, setDraft] = useState<Draft>({ name: '' });
  return (
    <Dialog opened onClose={onClose} title={`Gift idea for ${name}`} centered>
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        submitLabel="Add gift idea"
        isBusy={add.isPending}
        error={add.error?.message}
        onCancel={onClose}
        onSubmit={() => {
          const trimmed = draft.name.trim();
          if (trimmed === '') return;
          add.mutate({ id, name: trimmed }, { onSuccess: onClose });
        }}
      />
    </Dialog>
  );
}

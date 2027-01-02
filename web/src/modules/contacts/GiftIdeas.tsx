import { useState } from 'react';
import { Dialog, Form, ThingList } from '@/shared/ds';
import type { FormField, ThingItem } from '@/shared/ds';
import { shortDay } from '@/lib/dates';
import type { ListDetail } from '@/lib/wire';
import { useAddGift, useGifts, useGiveGift, useUngiveGift } from './usePeople';

const WORDS = {
  label: 'Gift ideas',
  noun: 'gift ideas',
  left: (count: number) => `${count} to give`,
  none: 'All given',
  countLabel: 'gift ideas to give',
};

function thingOf(item: ListDetail['items'][number]): ThingItem {
  return {
    id: String(item.id),
    name: item.name,
    isDone: item.isDone,
    ...(item.doneOn !== undefined && { detail: `Given ${shortDay(item.doneOn)}` }),
  };
}

/**
A person's gift ideas: the list held under them. A tick means given.
*/
export function GiftIdeas({ listId }: { listId: number | undefined }) {
  const gifts = useGifts(listId);
  return listId === undefined || gifts.data === undefined ? (
    <ThingList {...empty} />
  ) : (
    <GiftRows listId={listId} list={gifts.data} />
  );
}

const empty = { words: WORDS, items: [], onToggle: () => undefined };

function GiftRows({ listId, list }: { listId: number; list: ListDetail }) {
  const give = useGiveGift(listId);
  const ungive = useUngiveGift(listId);
  return (
    <ThingList
      words={WORDS}
      items={list.items.map((item) => thingOf(item))}
      isScrolling
      onToggle={(id, isDone) => {
        if (give.isPending || ungive.isPending) return;
        (isDone ? give : ungive).mutate(Number(id));
      }}
    />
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

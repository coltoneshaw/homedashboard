import { useState } from 'react';
import type { ListSummary } from '@/lib/wire';
import { useFamily } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useAddItem } from './useLists';

interface Draft {
  name: string;
  amount: string;
  unit: string;
  label: string;
  note: string;
  day: string;
  personId: string;
  price: string;
}

const fresh: Draft = {
  name: '',
  amount: '',
  unit: '',
  label: '',
  note: '',
  day: '',
  personId: '',
  price: '',
};

/**
The form's fields: the name, then only what this list's rows carry.
*/
function fieldsOf(list: ListSummary, people: readonly { id: number; name: string }[]) {
  const doesUse = (field: ListSummary['fields'][number]) => list.fields.includes(field);
  const fields: FormField<Draft>[] = [
    { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 80 },
  ];
  if (doesUse('amount'))
    fields.push(
      {
        kind: 'text',
        key: 'amount',
        label: 'How many',
        maxLength: 20,
        pattern: /^(?!0+(\.0+)?$)\d+(\.\d{1,3})?$/,
        patternError: 'Use a number above 0, like 2 or 1.5.',
      },
      { kind: 'text', key: 'unit', label: 'Unit', maxLength: 20 },
    );
  if (doesUse('price'))
    fields.push({
      kind: 'text',
      key: 'price',
      label: 'Price',
      maxLength: 12,
      pattern: /^\$?\d{1,6}(\.\d{1,2})?$/,
      patternError: 'Use dollars, like 24 or 24.50.',
    });
  if (doesUse('label'))
    fields.push({ kind: 'text', key: 'label', label: list.labelName ?? 'Label', maxLength: 40 });
  if (doesUse('note')) fields.push({ kind: 'text', key: 'note', label: 'Note', maxLength: 200 });
  if (doesUse('day')) fields.push({ kind: 'date', key: 'day', label: 'Day' });
  if (doesUse('person'))
    fields.push({
      kind: 'select',
      key: 'personId',
      label: 'Who',
      options: [
        { value: '', label: 'Nobody' },
        ...people.map((person) => ({ value: String(person.id), label: person.name })),
      ],
    });
  return fields;
}

/**
What a typed price is in cents: "$24.5" is 2450.
*/
const centsOf = (typed: string): number => Math.round(Number(typed.replace('$', '')) * 100);

/**
"Add something" to one list: the name and the fields the list uses. On a list
with amounts the server joins it to the same thing already there. Closes when
it goes through.
*/
export function ListAdder({
  list,
  opened,
  onClose,
}: {
  list: ListSummary;
  opened: boolean;
  onClose: () => void;
}) {
  const add = useAddItem(list.id);
  const family = useFamily();
  const [draft, setDraft] = useState(fresh);
  const close = () => {
    add.reset();
    setDraft(fresh);
    onClose();
  };
  return (
    <Dialog opened={opened} onClose={close} title="Add something">
      <Form
        fields={fieldsOf(list, family.people)}
        value={draft}
        onChange={setDraft}
        submitLabel="Add something"
        onCancel={close}
        error={add.error?.message}
        isBusy={add.isPending}
        onSubmit={(done) => {
          add.mutate(
            {
              name: done.name.trim(),
              ...(done.amount && { amount: done.amount }),
              ...(done.unit.trim() && { unit: done.unit.trim() }),
              ...(done.label.trim() && { label: done.label.trim() }),
              ...(done.note.trim() && { note: done.note.trim() }),
              ...(done.day && { day: done.day }),
              ...(done.personId && { personId: Number(done.personId) }),
              ...(done.price && { priceCents: centsOf(done.price) }),
            },
            { onSuccess: close },
          );
        }}
      />
    </Dialog>
  );
}

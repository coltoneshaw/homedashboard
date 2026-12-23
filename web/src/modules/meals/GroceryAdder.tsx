import { useState } from 'react';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useAddGrocery } from './useGroceries';

interface Draft {
  name: string;
  quantity: string;
  unit: string;
  store: string;
}

const fresh: Draft = { name: '', quantity: '', unit: '', store: '' };

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 80 },
  {
    kind: 'text',
    key: 'quantity',
    label: 'How many',
    maxLength: 20,
    pattern: /^(?!0+(\.0+)?$)\d+(\.\d{1,3})?$/,
    patternError: 'Use a number above 0, like 2 or 1.5.',
  },
  { kind: 'text', key: 'unit', label: 'Unit', maxLength: 20 },
  { kind: 'text', key: 'store', label: 'Store', maxLength: 40 },
];

/**
"Add something": the name, how many, the unit and the store. The server joins it
to the same thing already on the list. Closes when it goes through.
*/
export function GroceryAdder({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const add = useAddGrocery();
  const [draft, setDraft] = useState(fresh);
  const close = () => {
    add.reset();
    setDraft(fresh);
    onClose();
  };
  return (
    <Dialog opened={opened} onClose={close} title="Add something">
      <Form
        fields={fields}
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
              ...(done.quantity && { quantity: done.quantity }),
              ...(done.unit.trim() && { unit: done.unit.trim() }),
              ...(done.store.trim() && { store: done.store.trim() }),
            },
            { onSuccess: close },
          );
        }}
      />
    </Dialog>
  );
}

import { useState } from 'react';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';

interface Draft {
  name: string;
}

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'name', label: 'Meal we have', isRequired: true, maxLength: 80 },
];

/**
Adds a meal that is in the house, such as a frozen lasagna, so it can be picked
for a dinner. The same name again counts one more. Closes when it is sent.
*/
export function MealStockAdder({
  opened,
  onClose,
  onAdd,
}: {
  opened: boolean;
  onClose: () => void;
  onAdd: (name: string) => void;
}) {
  const [draft, setDraft] = useState<Draft>({ name: '' });
  const close = () => {
    setDraft({ name: '' });
    onClose();
  };
  return (
    <Dialog opened={opened} onClose={close} title="Add a meal we have">
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        submitLabel="Add"
        onCancel={close}
        onSubmit={(done) => {
          onAdd(done.name.trim());
          close();
        }}
      />
    </Dialog>
  );
}

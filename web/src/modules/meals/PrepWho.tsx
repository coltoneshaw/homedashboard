import { useState } from 'react';
import { useFamily } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';

interface WhoDraft {
  who: string;
}

interface PrepWhoProperties {
  /**
  The step being given to someone, or nothing when the dialog is closed.
  */
  step: { id: number; note: string; personId?: number } | undefined;
  onGive: (id: number, personId: number | undefined) => void;
  onClose: () => void;
}

/**
Who does a get-ahead step: any of the family, or "The cook" to hand it back to
the day's cook. Opened by the Who button a parent sees on the dinner.
*/
export function PrepWho({ step, onGive, onClose }: PrepWhoProperties) {
  const { people } = useFamily();
  const [asked, setAsked] = useState<WhoDraft>();
  const fields: FormField<WhoDraft>[] = [
    {
      kind: 'select',
      key: 'who',
      label: 'Who does it',
      options: [
        { value: '', label: 'The cook' },
        ...people.map((person) => ({ value: String(person.id), label: person.name })),
      ],
    },
  ];
  const draft = asked ?? { who: step?.personId === undefined ? '' : String(step.personId) };
  return (
    <Dialog opened={step !== undefined} onClose={onClose} title={step?.note ?? ''} centered>
      <Form
        fields={fields}
        value={draft}
        onChange={setAsked}
        submitLabel="Save"
        onCancel={onClose}
        onSubmit={(done) => {
          if (step) onGive(step.id, done.who === '' ? undefined : Number(done.who));
          setAsked(undefined);
          onClose();
        }}
      />
    </Dialog>
  );
}

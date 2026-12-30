import { useState } from 'react';
import { useNavigate } from 'react-router';
import type { ListInput } from '@/lib/wire';
import { useChange } from '@/lib/useChange';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useFamily } from './useFamily';

type Field = ListInput['fields'][number];

interface Draft {
  name: string;
  fields: readonly Field[];
  who: string;
  adds: ListInput['whoAdds'];
  whose: string;
  shows: readonly ('page' | 'plus')[];
}

const EVERYONE = 'Everyone in the family';
const PARENTS = 'Parents only';

const fresh: Draft = {
  name: '',
  fields: [],
  who: EVERYONE,
  adds: 'anyone',
  whose: '',
  shows: ['page', 'plus'],
};

const fieldsFor = (
  people: readonly { id: number; name: string }[],
): readonly FormField<Draft>[] => [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 60 },
  {
    kind: 'choices',
    key: 'fields',
    label: 'Each row has',
    options: [
      { value: 'note', label: 'Note' },
      { value: 'amount', label: 'Amount' },
      { value: 'label', label: 'Store' },
      { value: 'day', label: 'Day' },
      { value: 'person', label: 'Person' },
    ],
  },
  { kind: 'select', key: 'who', label: 'Who sees it', options: [EVERYONE, PARENTS] },
  {
    kind: 'select',
    key: 'adds',
    label: 'Who may add',
    options: [
      { value: 'anyone', label: 'Anyone' },
      { value: 'signedIn', label: 'Signed in' },
      { value: 'parents', label: 'Parents' },
    ],
  },
  {
    kind: 'select',
    key: 'whose',
    label: 'Whose it is',
    options: [
      { value: '', label: 'The family' },
      ...people.map((person) => ({ value: String(person.id), label: person.name })),
    ],
  },
  {
    kind: 'choices',
    key: 'shows',
    label: 'Where it shows',
    options: [
      { value: 'page', label: 'A page' },
      { value: 'plus', label: 'The plus' },
    ],
  },
];

/**
The form a parent makes a list with: its name, what each row has, who sees it,
who may add, whose it is and where it shows. A list with a page opens it
straight away; any list goes on a board from Arrange as "A list".
*/
export function NewListDialog({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const family = useFamily();
  const navigate = useNavigate();
  const make = useChange('POST /lists', (body: ListInput) => ({ body }));
  const [draft, setDraft] = useState<Draft>(fresh);
  const close = () => {
    make.reset();
    setDraft(fresh);
    onClose();
  };
  return (
    <Dialog opened={opened} onClose={close} title="New list">
      <Form
        fields={fieldsFor(family.people)}
        value={draft}
        onChange={setDraft}
        submitLabel="Make the list"
        onCancel={close}
        isBusy={make.isPending}
        error={make.error?.message}
        onSubmit={(done) => {
          make.mutate(
            {
              name: done.name.trim(),
              fields: [...done.fields],
              isForEveryone: done.who === EVERYONE,
              whoAdds: done.adds,
              ...(done.whose && { personId: Number(done.whose) }),
              isOnPlus: done.shows.includes('plus'),
              hasPage: done.shows.includes('page'),
            },
            {
              onSuccess: (list) => {
                close();
                if (list.hasPage) void navigate(`/lists/${list.id}`);
              },
            },
          );
        }}
      />
    </Dialog>
  );
}

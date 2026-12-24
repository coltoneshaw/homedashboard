import { useState } from 'react';
import { useNavigate } from 'react-router';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useMakeBoard } from './useMadeBoards';

interface Draft {
  name: string;
  who: string;
}

const PARENTS = 'Parents only';
const EVERYONE = 'Everyone in the family';

const fields: readonly FormField<Draft>[] = [
  {
    kind: 'text',
    key: 'name',
    label: 'Name',
    description: '40 characters at most',
    isRequired: true,
    maxLength: 40,
  },
  { kind: 'select', key: 'who', label: 'Who sees it', options: [PARENTS, EVERYONE] },
];

/**
The small form a parent makes a board with: its name, and whether the whole
family sees it. The new board opens straight away, ready to arrange.
*/
export function NewBoardDialog({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const navigate = useNavigate();
  const make = useMakeBoard();
  const [draft, setDraft] = useState<Draft>({ name: '', who: PARENTS });
  const [wasOpen, setWasOpen] = useState(opened);
  // A refusal belongs to the try it answered: opening or closing the form clears it.
  if (wasOpen !== opened) {
    setWasOpen(opened);
    make.reset();
  }
  return (
    <Dialog opened={opened} onClose={onClose} title="New board">
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        submitLabel="Make the board"
        onCancel={onClose}
        isBusy={make.isPending}
        error={make.error?.message}
        onSubmit={(done) => {
          make.mutate(
            { name: done.name.trim(), everyone: done.who === EVERYONE },
            {
              onSuccess: (board) => {
                setDraft({ name: '', who: PARENTS });
                onClose();
                void navigate(`/boards/${board.key}`, { state: { isNew: true } });
              },
            },
          );
        }}
      />
    </Dialog>
  );
}

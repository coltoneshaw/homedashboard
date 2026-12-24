import { useState } from 'react';
import { useNavigate } from 'react-router';
import { Button, ConfirmDialog, Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useRemoveBoard, useRenameBoard } from './useMadeBoards';

interface Draft {
  name: string;
}

const fields: readonly FormField<Draft>[] = [
  {
    kind: 'text',
    key: 'name',
    label: 'Name',
    description: '40 characters at most',
    isRequired: true,
    maxLength: 40,
  },
];

/**
The Board button of a board a parent made: Rename, and Remove, which asks
first. The server says who may; a refusal is shown in the form.
*/
export function BoardMenu({ boardKey, name }: { boardKey: string; name: string }) {
  const navigate = useNavigate();
  const rename = useRenameBoard();
  const remove = useRemoveBoard();
  const [isOpen, setIsOpen] = useState(false);
  const [isRemoving, setIsRemoving] = useState(false);
  const [draft, setDraft] = useState<Draft>({ name });
  const close = () => {
    setIsOpen(false);
  };
  return (
    <>
      <Button
        kind="quiet"
        onClick={() => {
          setDraft({ name });
          rename.reset();
          setIsOpen(true);
        }}
      >
        Board
      </Button>
      <Dialog opened={isOpen} onClose={close} title={name}>
        <Form
          fields={fields}
          value={draft}
          onChange={setDraft}
          submitLabel="Rename"
          onCancel={close}
          isBusy={rename.isPending}
          error={rename.error?.message}
          footStart={
            <Button
              kind="danger"
              onClick={() => {
                setIsOpen(false);
                setIsRemoving(true);
              }}
            >
              Remove
            </Button>
          }
          onSubmit={(done) => {
            rename.mutate({ key: boardKey, name: done.name.trim() }, { onSuccess: close });
          }}
        />
      </Dialog>
      <ConfirmDialog
        opened={isRemoving}
        title={`Remove ${name}?`}
        confirmLabel="Remove the board"
        cancelLabel="Keep it"
        onClose={() => {
          setIsRemoving(false);
        }}
        onConfirm={async () => {
          await remove.mutateAsync(boardKey);
          void navigate('/today', { replace: true });
        }}
      >
        The board and its tiles go. What the tiles showed is not touched. This cannot be undone.
      </ConfirmDialog>
    </>
  );
}

import { useState } from 'react';
import { useFamily } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import { useAddChoreJob } from '../api/useChoreJobEdits';
import { useChoresBoard } from '../api/useChoresBoard';
import type { JobRow } from './jobForm';
import { blankJob, inputOf, jobFields } from './jobForm';

interface AddJobDialogProperties {
  opened: boolean;
  onClose: () => void;
  /**
  Whose job it is to start with; left out, it is up for grabs and Who says Anyone.
  */
  personId?: number | undefined;
}

function AddJobForm({ onClose, personId }: Omit<AddJobDialogProperties, 'opened'>) {
  const { people } = useFamily();
  const board = useChoresBoard();
  const add = useAddChoreJob();
  const [edited, setEdited] = useState<JobRow>();
  // Until the board answers the stars start at 1; a field the person has touched is theirs.
  const draft = edited ?? blankJob(board.data?.defaultStars ?? 1, personId);
  const [refusal, setRefusal] = useState<string>();
  const [isSending, setSending] = useState(false);
  const submit = async (row: JobRow) => {
    if (isSending) return;
    setRefusal(undefined);
    setSending(true);
    try {
      await add.mutateAsync(inputOf(row));
      onClose();
    } catch (error: unknown) {
      setRefusal(error instanceof Error ? error.message : 'That did not save.');
    } finally {
      setSending(false);
    }
  };
  return (
    <Form
      fields={jobFields(
        people.map((person) => ({ id: String(person.id), name: person.name, color: person.color })),
        'Anyone',
      )}
      value={draft}
      onChange={setEdited}
      isBusy={isSending}
      error={refusal}
      onSubmit={submit}
      onCancel={onClose}
    />
  );
}

/**
The Add job form in a dialog, as Admin Chores has it, started for one person or for anyone. A refusal shows the server's sentence and the dialog stays.
*/
export function AddJobDialog({ opened, onClose, personId }: AddJobDialogProperties) {
  return (
    <Dialog opened={opened} onClose={onClose} title="Add job">
      {opened ? <AddJobForm onClose={onClose} personId={personId} /> : null}
    </Dialog>
  );
}

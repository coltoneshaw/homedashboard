import { useState } from 'react';
import { Dialog, Form } from '@/shared/ds';
import { useNow } from '@/shared/board';
import { useAddChoreJob } from '../api/useChoreJobEdits';
import { useChoresBoard } from '../api/useChoresBoard';
import type { JobRow } from './jobForm';
import { blankJob, inputOf, jobFields } from './jobForm';
import { useFamilyRows } from './useFamilyRows';
import { useSubmit } from './useSubmit';

interface AddJobDialogProperties {
  opened: boolean;
  onClose: () => void;
  /**
  Whose job it is to start with; left out, it is up for grabs and Who says Anyone.
  */
  personId?: number | undefined;
}

function AddJobForm({ onClose, personId }: Omit<AddJobDialogProperties, 'opened'>) {
  const people = useFamilyRows();
  const board = useChoresBoard();
  const add = useAddChoreJob();
  const { today } = useNow();
  const [edited, setEdited] = useState<JobRow>();
  // Until the board answers the stars start at 1; a field the person has touched is theirs.
  const draft = edited ?? blankJob(board.data?.defaultStars ?? 1, today, personId);
  const { send, isSending, refusal } = useSubmit(onClose);
  const submit = (row: JobRow) => send(() => add.mutateAsync(inputOf(row)));
  return (
    <Form
      fields={jobFields(people, 'Anyone')}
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

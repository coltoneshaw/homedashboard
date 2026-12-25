import { useRef, useState } from 'react';
import type { FitnessWorkoutDetail } from '@/lib/wire';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useEditWorkout } from './useEditWorkout';
import { editOf } from './workoutWords';
import type { EditDraft as Draft } from './workoutWords';

/**
The name and the note. Strava keeps the name of a workout it read, so there
only the note is asked.
*/
function fieldsFor(detail: FitnessWorkoutDetail): readonly FormField<Draft>[] {
  return [
    {
      kind: 'text',
      key: 'title',
      label: 'Name',
      maxLength: 60,
      isRequired: detail.workout.kind === 'other',
      isShown: () => !detail.workout.isFromStrava,
    },
    { kind: 'textarea', key: 'note', label: 'Note', maxLength: 500 },
  ];
}

interface EditWorkoutDialogProperties {
  detail: FitnessWorkoutDetail;
  isOpen: boolean;
  onClose: () => void;
}

/**
Changes a session's name and note. The server says what it keeps: its
refusal shows in the form in its own words.
*/
export function EditWorkoutDialog({ detail, isOpen, onClose }: EditWorkoutDialogProperties) {
  return (
    <Dialog opened={isOpen} onClose={onClose} title="Edit">
      {isOpen ? <EditBody detail={detail} onClose={onClose} /> : null}
    </Dialog>
  );
}

function EditBody({ detail, onClose }: { detail: FitnessWorkoutDetail; onClose: () => void }) {
  const edit = useEditWorkout();
  const [draft, setDraft] = useState<Draft>({
    title: detail.workout.title,
    note: detail.workout.note,
  });
  // A second tap before the first answer is back sends nothing.
  const sending = useRef(false);
  return (
    <Form
      fields={fieldsFor(detail)}
      value={draft}
      onChange={setDraft}
      isBusy={edit.isPending}
      error={edit.error?.message}
      onCancel={onClose}
      submitLabel="Save"
      onSubmit={(value) => {
        if (sending.current) return;
        sending.current = true;
        edit.mutate(
          { id: detail.workout.id, edit: editOf(detail, value) },
          {
            onSuccess: onClose,
            onSettled: () => {
              sending.current = false;
            },
          },
        );
      }}
    />
  );
}

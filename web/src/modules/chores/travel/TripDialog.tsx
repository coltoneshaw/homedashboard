import { useState } from 'react';
import { useFamily, useNow } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import type { ChoreTrip } from '@/lib/wire';
import { useChoreJobs } from '../api/useChoreJobs';
import { useAddChoreTrip, useChangeChoreTrip } from '../api/useChoreTripEdits';
import { CHOOSE_WHO, blankTrip, draftOf, inputOf, tripFields, withJobs } from './tripForm';
import type { TripDraft } from './tripForm';

interface TripDialogProperties {
  opened: boolean;
  onClose: () => void;
  /**
  The trip to change; left out, the dialog adds one.
  */
  trip?: ChoreTrip | undefined;
}

function TripForm({ onClose, trip }: Omit<TripDialogProperties, 'opened'>) {
  const { people } = useFamily();
  const { today } = useNow();
  const jobs = useChoreJobs().data?.jobs ?? [];
  const add = useAddChoreTrip();
  const change = useChangeChoreTrip();
  const [draft, setDraft] = useState<TripDraft>(() =>
    trip === undefined ? blankTrip(today) : draftOf(trip),
  );
  const [refusal, setRefusal] = useState<string>();
  const [isSending, setSending] = useState(false);
  const submit = async (given: TripDraft) => {
    if (isSending) return;
    if (given.who === '') {
      setRefusal(CHOOSE_WHO);
      return;
    }
    setRefusal(undefined);
    setSending(true);
    try {
      const body = inputOf(given, jobs);
      if (trip === undefined) await add.mutateAsync(body);
      else await change.mutateAsync({ id: trip.id, trip: body });
      onClose();
    } catch (error: unknown) {
      setRefusal(error instanceof Error ? error.message : 'That did not save.');
    } finally {
      setSending(false);
    }
  };
  const shown = withJobs(draft, jobs);
  return (
    <Form
      fields={tripFields(people, jobs, shown)}
      value={shown}
      onChange={setDraft}
      isBusy={isSending}
      error={refusal}
      submitLabel="Save trip"
      onSubmit={submit}
      onCancel={onClose}
    />
  );
}

/**
The trip form in a dialog: who is away, the days, where, and what happens to each of their jobs. A refusal shows the server's sentence and the dialog stays.
*/
export function TripDialog({ opened, onClose, trip }: TripDialogProperties) {
  return (
    <Dialog
      opened={opened}
      onClose={onClose}
      title={trip === undefined ? 'Add a trip' : 'Change trip'}
    >
      {opened ? <TripForm onClose={onClose} trip={trip} /> : null}
    </Dialog>
  );
}

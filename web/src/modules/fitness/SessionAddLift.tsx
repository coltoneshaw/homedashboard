import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import type { FitnessSession } from '@/lib/wire';
import { Button, Form, Icon, Panel, type FormField } from '@/shared/ds';
import { addDraftAfter, addInputOf, BLANK_ADD, type LiftAddDraft } from './addLiftWords';
import { useWeightUnit } from './fitnessSettings';
import { useAddSessionLift, useFitnessExercises } from './useFitnessSessions';

function fieldsFor(names: readonly string[], unit: string): readonly FormField<LiftAddDraft>[] {
  return [
    {
      kind: 'select',
      key: 'name',
      label: 'Exercise',
      options: names,
      isOpenEnded: true,
      maxLength: 40,
    },
    { kind: 'switch', key: 'isTimed', label: 'Timed' },
    { kind: 'amount', key: 'sets', label: 'Sets', min: 1, max: 20 },
    {
      kind: 'amount',
      key: 'reps',
      label: 'Reps',
      min: 1,
      max: 100,
      isShown: (draft) => !draft.isTimed,
    },
    {
      kind: 'amount',
      key: 'seconds',
      label: 'Seconds',
      min: 1,
      max: 3600,
      isShown: (draft) => draft.isTimed,
    },
    {
      kind: 'amount',
      key: 'weight',
      label: 'Weight',
      min: 0,
      max: 3000,
      unit,
      scale: 10,
      zeroLabel: 'Body',
    },
  ];
}

/**
Adds an exercise under the last card: a button, then a form filled from what the person knows.
*/
export function SessionAddLift({ session }: { session: FitnessSession }) {
  const [isOpen, setOpen] = useState(false);
  if (!isOpen) {
    return (
      <Button
        kind="soft"
        size="lg"
        fullWidth
        leftSection={<Icon of={IconPlus} size="sm" />}
        onClick={() => {
          setOpen(true);
        }}
      >
        Add exercise
      </Button>
    );
  }
  return (
    <AddLiftForm
      session={session}
      onClose={() => {
        setOpen(false);
      }}
    />
  );
}

function AddLiftForm({ session, onClose }: { session: FitnessSession; onClose: () => void }) {
  const add = useAddSessionLift();
  const exercises = useFitnessExercises(session.personId);
  const unit = useWeightUnit();
  const [draft, setDraft] = useState<LiftAddDraft>(BLANK_ADD);
  const known = exercises.data?.exercises ?? [];
  const taken = new Set(session.lifts.map((lift) => lift.name.toLowerCase()));
  const names = known.map((each) => each.name).filter((name) => !taken.has(name.toLowerCase()));
  return (
    <Panel kind="surface" p="md">
      <Form
        fields={fieldsFor(names, unit)}
        value={draft}
        onChange={(next) => {
          setDraft(addDraftAfter(draft, next, known));
        }}
        isBusy={add.isPending}
        error={add.error?.message}
        onCancel={onClose}
        submitLabel="Add exercise"
        onSubmit={async (value) => {
          await add.mutateAsync({ id: session.id, lift: addInputOf(value) });
          onClose();
        }}
      />
    </Panel>
  );
}

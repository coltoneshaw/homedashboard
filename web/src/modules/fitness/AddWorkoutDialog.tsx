import { Stack } from '@mantine/core';
import { useState } from 'react';
import { useNow } from '@/shared/board';
import { Dialog, Form, Text, ViewSwitcher } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { FormField } from '@/shared/ds';
import { blankDraft, BLANK_LIFT, filledDraft, inputOf, paceOf } from './addWords';
import type { AddDraft, AddKind as Kind } from './addWords';
import { kindWord } from './kinds';
import { useAddWorkout } from './useAddWorkout';
import { useFitnessNext } from './useFitnessNext';
import { useStrength } from './useStrength';
import { useWeightUnit } from './fitnessSettings';
import type { WeightUnit } from './fitnessSettings';

// Offered when a parent has not lifted yet; any other name can be typed.
const STARTERS = ['Squat', 'Bench press', 'Deadlift', 'Overhead press', 'Barbell row'];

function fieldsFor(
  kind: Kind,
  liftNames: readonly string[],
  unit: WeightUnit,
): readonly FormField<AddDraft>[] {
  const day: FormField<AddDraft> = { kind: 'date', key: 'day', label: 'Day', isRequired: true };
  const name: FormField<AddDraft> = { kind: 'text', key: 'title', label: 'Name', maxLength: 60 };
  const note: FormField<AddDraft> = {
    kind: 'textarea',
    key: 'note',
    label: 'Note',
    maxLength: 500,
  };
  if (kind === 'other') {
    return [
      { ...name, isRequired: true },
      day,
      { kind: 'amount', key: 'minutes', label: 'Minutes', min: 1, max: 2880, isRequired: true },
      { kind: 'switch', key: 'counts', label: 'Counts toward the plan' },
      note,
    ];
  }
  if (kind === 'run') {
    return [
      name,
      day,
      {
        kind: 'amount',
        key: 'distance',
        label: 'Distance',
        min: 0,
        max: 100,
        unit: 'mi',
        scale: 100,
      },
      { kind: 'duration', key: 'time', label: 'Time', min: 1, max: 172_800 },
      { kind: 'figure', key: 'pace', label: 'Pace', value: paceOf },
      note,
    ];
  }
  return [
    name,
    day,
    {
      kind: 'group',
      key: 'lifts',
      label: 'Lifts',
      rowName: 'lift',
      addLabel: 'Add a lift',
      blank: BLANK_LIFT,
      max: 20,
      maxNote: 'Twenty lifts at most',
      fields: [
        {
          kind: 'select',
          key: 'name',
          label: 'Lift',
          options: liftNames,
          isOpenEnded: true,
          maxLength: 40,
        },
        { kind: 'amount', key: 'sets', label: 'Sets', min: 1, max: 20 },
        {
          kind: 'amount',
          key: 'reps',
          label: 'Reps',
          min: 0,
          max: 100,
          isShown: (row) => row.seconds === '',
        },
        {
          kind: 'amount',
          key: 'seconds',
          label: 'Seconds',
          min: 1,
          max: 3600,
          isShown: (row) => row.seconds !== '',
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
        {
          kind: 'sets',
          key: 'each',
          label: 'Each set',
          rowName: 'set',
          addLabel: 'Add a set',
          closeLabel: 'Same every set',
          max: 20,
          maxNote: 'Twenty sets at most',
          blank: { reps: '', weight: '' },
          starts: (row) =>
            Array.from({ length: Number(row.sets) || 0 }, () => ({
              reps: row.reps,
              weight: row.weight,
            })),
          fields: [
            { kind: 'amount', key: 'reps', label: 'Reps', min: 0, max: 100 },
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
          ],
        },
      ],
    },
    note,
  ];
}

interface AddWorkoutDialogProperties {
  personId: number;
  name: string;
  kind: Kind;
  isOpen: boolean;
  onClose: () => void;
}

/**
The one form for a session: Lift or Run at the top, then what that kind asks.
*/
export function AddWorkoutDialog({
  personId,
  name,
  kind,
  isOpen,
  onClose,
}: AddWorkoutDialogProperties) {
  const [shown, setShown] = useState<Kind>(kind);
  return (
    <Dialog
      opened={isOpen}
      onClose={onClose}
      title={
        shown === 'other'
          ? `Add workout for ${name}`
          : `Add ${kindWord(shown).toLowerCase()} for ${name}`
      }
    >
      {isOpen ? (
        <AddBody personId={personId} kind={shown} onKind={setShown} onClose={onClose} />
      ) : null}
    </Dialog>
  );
}

function AddBody({
  personId,
  kind,
  onKind,
  onClose,
}: {
  personId: number;
  kind: Kind;
  onKind: (kind: Kind) => void;
  onClose: () => void;
}) {
  const { today } = useNow();
  return (
    <Stack gap="md">
      <ViewSwitcher
        label="Kind of session"
        options={[
          { value: 'lift', label: 'Lift' },
          { value: 'run', label: 'Run' },
          { value: 'other', label: 'Other' },
        ]}
        value={kind}
        onChange={onKind}
      />
      {kind === 'other' ? (
        <AddForm personId={personId} kind={kind} start={blankDraft(today)} onClose={onClose} />
      ) : (
        <Filled key={kind} personId={personId} kind={kind} today={today} onClose={onClose} />
      )}
    </Stack>
  );
}

/**
A lift or a run opens filled from the next session the server worked out for
that person today; with nothing planned it opens blank and says so.
*/
function Filled({
  personId,
  kind,
  today,
  onClose,
}: {
  personId: number;
  kind: 'lift' | 'run';
  today: string;
  onClose: () => void;
}) {
  const next = useFitnessNext(personId, { day: today, kind });
  return (
    <QueryState query={next} errorTitle="Could not load the plan">
      {(data) => (
        <Stack gap="md">
          {data.isPlanned ? null : (
            <Text size="sm" tone="quiet">
              Nothing planned today
            </Text>
          )}
          <AddForm
            personId={personId}
            kind={kind}
            start={filledDraft(today, data)}
            onClose={onClose}
          />
        </Stack>
      )}
    </QueryState>
  );
}

function AddForm({
  personId,
  kind,
  start,
  onClose,
}: {
  personId: number;
  kind: Kind;
  start: AddDraft;
  onClose: () => void;
}) {
  const add = useAddWorkout();
  const strength = useStrength();
  const [draft, setDraft] = useState<AddDraft>(start);
  const theirs = (strength.data?.lifts ?? [])
    .filter((lift) => lift.personId === personId)
    .map((lift) => lift.lift);
  const liftNames = [...new Set([...theirs, ...STARTERS])];
  const unit = useWeightUnit();
  return (
    <Form
      fields={fieldsFor(kind, liftNames, unit)}
      value={draft}
      onChange={setDraft}
      isBusy={add.isPending}
      error={add.error?.message}
      onCancel={onClose}
      submitLabel="Save"
      onSubmit={async (value) => {
        await add.mutateAsync(inputOf(value, personId, kind));
        onClose();
      }}
    />
  );
}

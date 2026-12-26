import { Stack } from '@mantine/core';
import { useState } from 'react';
import { SectionHeader } from '@/shared/admin';
import { Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { barLeast, barMost, useFitnessSettings, useSaveFitnessSettings } from './fitnessSettings';
import type { FitnessSettings } from './fitnessSettings';

interface Draft {
  weightUnit: FitnessSettings['weightUnit'];
  /**
  The bar in tenths of the unit as typed; empty is the usual bar.
  */
  bar: string;
}

const units = [
  { value: 'lb', label: 'Pounds' },
  { value: 'kg', label: 'Kilograms' },
] as const;

const fields: readonly FormField<Draft>[] = [
  { kind: 'select', key: 'weightUnit', label: 'Weight unit', options: units },
  {
    kind: 'amount',
    key: 'bar',
    label: 'Bar',
    min: barLeast,
    max: barMost,
    step: 0.5,
    scale: 10,
    zeroLabel: 'Usual',
  },
];

function draftOf(saved: FitnessSettings): Draft {
  return { weightUnit: saved.weightUnit, bar: saved.barTenth === 0 ? '' : String(saved.barTenth) };
}

function FitnessForm({ saved }: { saved: FitnessSettings }) {
  const save = useSaveFitnessSettings();
  const [draft, setDraft] = useState(() => draftOf(saved));
  return (
    <Stack gap="xs">
      <SectionHeader
        title="Fitness"
        about="Every weight is kept in this unit. Changing it converts nothing. An empty bar is 45 lb or 20 kg."
      />
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        error={save.error?.message}
        isBusy={save.isPending}
        onSubmit={(done) => {
          if (save.isPending) return;
          save.mutate({
            weightUnit: done.weightUnit,
            barTenth: done.bar === '' ? 0 : Number(done.bar),
          });
        }}
      />
    </Stack>
  );
}

/**
The unit weights are kept in, and the household's bar.
*/
export function FitnessAdmin() {
  const saved = useFitnessSettings();
  // Starts again from what is saved when that changes, such as when it first arrives.
  return <FitnessForm key={JSON.stringify(saved)} saved={saved} />;
}

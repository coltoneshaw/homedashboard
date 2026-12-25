import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, expectTypeOf, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

type Set = Record<'reps' | 'weight', string>;
type Lift = Record<'name' | 'sets' | 'reps' | 'weight', string> & { each: Set[] };
interface Workout {
  lifts: Lift[];
}

const blankSet: Set = { reps: '', weight: '' };
const blank: Lift = { name: '', sets: '', reps: '', weight: '', each: [] };

const fields: readonly FormField<Workout>[] = [
  {
    kind: 'group',
    key: 'lifts',
    label: 'Lifts',
    rowName: 'lift',
    addLabel: 'Add a lift',
    max: 3,
    maxNote: 'Three lifts at most',
    blank,
    note: (row) => (row.name === 'Squat' ? 'Last 5 x 5 at 245' : undefined),
    fields: [
      {
        kind: 'select',
        key: 'name',
        label: 'Lift',
        options: ['Squat', 'Deadlift'],
        isOpenEnded: true,
        maxLength: 20,
      },
      { kind: 'amount', key: 'sets', label: 'Sets', min: 1, max: 20 },
      { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
      {
        kind: 'amount',
        key: 'weight',
        label: 'Weight',
        min: 0,
        max: 1000,
        unit: 'lb',
        scale: 10,
        zeroLabel: 'Body',
      },
      {
        kind: 'figure',
        key: 'total',
        label: 'Total reps',
        value: (row) =>
          row.sets === '' || row.reps === ''
            ? undefined
            : String(Number(row.sets) * Number(row.reps)),
      },
      {
        kind: 'sets',
        key: 'each',
        label: 'Each set',
        rowName: 'set',
        addLabel: 'Add a set',
        closeLabel: 'Same every set',
        max: 10,
        maxNote: 'Ten sets at most',
        blank: blankSet,
        starts: (row) =>
          Array.from({ length: Number(row.sets) || 0 }, () => ({
            reps: row.reps,
            weight: row.weight,
          })),
        fields: [
          { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
          { kind: 'amount', key: 'weight', label: 'Weight', min: 0, max: 1000, scale: 10 },
        ],
      },
    ],
  },
];

function setup(lift: Partial<Lift>, onSubmit: (sent: Workout) => void = vi.fn()) {
  const seen: Workout[] = [];
  function Sample() {
    const [draft, setDraft] = useState<Workout>({ lifts: [{ ...blank, ...lift }] });
    seen.push(draft);
    return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
  }
  renderUi(<Sample />);
  return () => seen.at(-1)?.lifts[0];
}

const lift = () => screen.getByRole('group', { name: 'Lift 1' });

describe('a note under a group row', () => {
  it.each([
    { name: 'a row the caller has a line for', lift: { name: 'Squat' }, says: true },
    { name: 'a row it has none for', lift: { name: 'Deadlift' }, says: false },
  ])('is drawn for $name and tied to the row', ({ lift: given, says }) => {
    setup(given);
    if (says) {
      expect(screen.getByText('Last 5 x 5 at 245')).toBeVisible();
      expect(lift()).toHaveAccessibleDescription('Last 5 x 5 at 245');
    } else {
      expect(screen.queryByText(/Last 5/)).not.toBeInTheDocument();
    }
  });
});

describe('a word for zero', () => {
  it.each([
    { name: 'nothing', weight: '' },
    { name: 'a typed 0', weight: '0' },
  ])('stands in for $name, and holds what was held', ({ weight }) => {
    const last = setup({ name: 'Squat', weight });
    const box = within(lift()).getByRole('textbox', { name: 'Weight' });
    expect(box).toHaveValue('');
    expect(box).toHaveAttribute('placeholder', 'Body');
    expect(last()?.weight).toBe(weight);
  });

  it('is replaced by a number that is typed', async () => {
    const last = setup({ name: 'Squat', weight: '0' });
    const box = within(lift()).getByRole('textbox', { name: 'Weight' });
    await userEvent.type(box, '45');
    expect(box).toHaveValue('45');
    expect(last()?.weight).toBe('450');
  });
});

describe('a figure', () => {
  it.each([
    { name: 'shown when it has a value', given: { sets: '5', reps: '5' }, says: '25' },
    { name: 'left out when it has none', given: { sets: '5' }, says: undefined },
  ])('is $name', ({ given, says }) => {
    const last = setup({ name: 'Squat', ...given });
    if (says === undefined) {
      expect(screen.queryByText('Total reps')).not.toBeInTheDocument();
    } else {
      expect(screen.getByText('Total reps')).toBeVisible();
      expect(screen.getByText(says)).toBeVisible();
    }
    expect(last()).not.toHaveProperty('total');
  });
});

describe('the sets that an opened Each set started with', () => {
  it('follow Sets and Reps while no set has been edited', async () => {
    const last = setup({ name: 'Squat', sets: '2', reps: '5', weight: '2500' });
    await userEvent.click(screen.getByRole('button', { name: 'Each set' }));
    expect(last()?.each).toHaveLength(2);
    const sets = within(lift()).getByRole('textbox', { name: 'Sets' });
    await userEvent.clear(sets);
    await userEvent.type(sets, '4');
    expect(last()?.each).toHaveLength(4);
    const reps = within(lift()).getByRole('textbox', { name: 'Reps' });
    await userEvent.clear(reps);
    await userEvent.type(reps, '3');
    expect(last()?.each.map((set) => set.reps)).toEqual(['3', '3', '3', '3']);
  });

  it('are left alone once one is edited', async () => {
    const last = setup({ name: 'Squat', sets: '2', reps: '5', weight: '2500' });
    await userEvent.click(screen.getByRole('button', { name: 'Each set' }));
    const editedReps = screen.getByRole('textbox', { name: 'Set 2 reps' });
    await userEvent.clear(editedReps);
    await userEvent.type(editedReps, '3');
    const sets = within(lift()).getByRole('textbox', { name: 'Sets' });
    await userEvent.clear(sets);
    await userEvent.type(sets, '4');
    expect(last()?.each).toEqual([
      { reps: '5', weight: '2500' },
      { reps: '3', weight: '2500' },
    ]);
  });
});

describe('a choice that takes a new name', () => {
  it.each([
    { name: 'a new name is held as typed', typed: 'Landmine press', held: 'Landmine press' },
    { name: 'a name matching an option by case becomes the option', typed: 'squat', held: 'Squat' },
    { name: 'a name is trimmed', typed: '  Row  ', held: 'Row' },
  ])('holds $name', async ({ typed, held }) => {
    const last = setup({});
    const box = within(lift()).getByRole('combobox', { name: 'Lift' });
    await userEvent.type(box, typed);
    await userEvent.tab();
    expect(last()?.name).toBe(held);
  });

  it('keeps a typed name to its most', async () => {
    const last = setup({});
    await userEvent.type(
      within(lift()).getByRole('combobox', { name: 'Lift' }),
      'abcdefghijklmnopqrstuvwxyz',
    );
    expect(last()?.name).toBe('abcdefghijklmnopqrst');
  });
});

describe('a choice that takes a new name, sent with Enter', () => {
  it.each([
    { name: 'a name with a space and another case', typed: 'squat ', sent: 'Squat' },
    { name: 'a new name with spaces round it', typed: ' Landmine press ', sent: 'Landmine press' },
  ])('sends $name settled, without leaving the box', async ({ typed, sent }) => {
    const onSubmit = vi.fn();
    setup({ sets: '3', reps: '5' }, onSubmit);
    await userEvent.type(within(lift()).getByRole('combobox', { name: 'Lift' }), typed + '{Enter}');
    expect(onSubmit).toHaveBeenCalledTimes(1);
    const [[body]] = onSubmit.mock.calls as [[Workout]];
    expect(body.lifts[0]?.name).toBe(sent);
  });
});

describe('the options of an open-ended choice', () => {
  it('are plain names: a name with another label is refused by the types', () => {
    type Asked = FormField<Workout>;
    expectTypeOf<{
      kind: 'select';
      key: 'lifts';
      label: string;
      isOpenEnded: true;
      options: { value: string; label: string }[];
    }>().not.toExtend<Asked>();
  });
});

// Edit goal: "Counts from" over "next week" read as two things; with no label
// the figure's own words say it on one line.
describe('a figure', () => {
  it.each([
    {
      name: 'with a label',
      label: 'Counts from',
      value: 'next week',
      lines: ['Counts from', 'next week'],
    },
    {
      name: 'with no label',
      label: '',
      value: 'Counts from next week',
      lines: ['Counts from next week'],
    },
  ])('draws its words $name', ({ label, value, lines }) => {
    const shown: readonly FormField<{ title: string }>[] = [
      { kind: 'figure', key: 'starts', label, value: () => value },
    ];
    const { container } = renderUi(
      <Form
        fields={shown}
        value={{ title: '' }}
        onChange={() => undefined}
        onSubmit={() => undefined}
      />,
    );
    const texts = [...container.querySelectorAll('p')].map((line) => line.textContent);
    expect(texts).toEqual(lines);
  });
});

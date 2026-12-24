import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

type Set = Record<'reps' | 'weight', string>;
// A group row is a type alias, not an interface: an interface has no index signature to match a row.
// eslint-disable-next-line @typescript-eslint/consistent-type-definitions -- see above
type Lift = { name: string; reps: string; weight: string; time: string; sets: Set[] };
interface Workout {
  lifts: Lift[];
}

const blankSet: Set = { reps: '', weight: '' };
const blank: Lift = { name: '', reps: '', weight: '', time: '', sets: [] };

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
    fields: [
      { kind: 'text', key: 'name', label: 'Lift' },
      { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
      { kind: 'duration', key: 'time', label: 'Time', min: 1, max: 3600 },
      { kind: 'amount', key: 'weight', label: 'Weight', min: 0, max: 1000, unit: 'lb', scale: 10 },
      {
        kind: 'sets',
        key: 'sets',
        label: 'Each set',
        rowName: 'set',
        addLabel: 'Add a set',
        closeLabel: 'Same every set',
        max: 3,
        maxNote: 'Three sets at most',
        blank: blankSet,
        starts: (row) => [
          { reps: row.reps, weight: row.weight },
          { reps: row.reps, weight: row.weight },
        ],
        fields: [
          { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
          {
            kind: 'amount',
            key: 'weight',
            label: 'Weight',
            min: 0,
            max: 1000,
            unit: 'lb',
            scale: 10,
          },
        ],
      },
    ],
  },
];

function setup(lifts: Lift[]) {
  const onSubmit = vi.fn();
  const seen: Workout[] = [];
  function Sample() {
    const [draft, setDraft] = useState<Workout>({ lifts });
    seen.push(draft);
    return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
  }
  renderUi(<Sample />);
  return { onSubmit, last: () => seen.at(-1)?.lifts };
}

const squat: Lift = { name: 'Squat', reps: '5', weight: '2500', time: '', sets: [] };

describe('an amount in a group row', () => {
  it('shows what the wire holds as the person thinks of it, with its unit', () => {
    setup([squat]);
    const lift = screen.getByRole('group', { name: 'Lift 1' });
    expect(within(lift).getByRole('textbox', { name: 'Weight' })).toHaveValue('250');
    expect(within(lift).getByText('lb')).toBeVisible();
  });

  it.each([
    { name: 'a whole number back in tenths', typed: '255', held: '2550' },
    { name: 'a decimal back in tenths', typed: '252.5', held: '2525' },
    { name: 'nothing as empty, not 0', typed: '', held: '' },
  ])('holds $name', async ({ typed, held }) => {
    const { last } = setup([squat]);
    const box = within(screen.getByRole('group', { name: 'Lift 1' })).getByRole('textbox', {
      name: 'Weight',
    });
    await userEvent.clear(box);
    if (typed !== '') await userEvent.type(box, typed);
    expect(last()?.[0]?.weight).toBe(held);
  });

  it('keeps a point while it is typed, and an amount left empty stays empty', async () => {
    const { last } = setup([{ ...squat, weight: '' }]);
    const box = within(screen.getByRole('group', { name: 'Lift 1' })).getByRole('textbox', {
      name: 'Weight',
    });
    expect(box).toHaveValue('');
    await userEvent.type(box, '12.');
    expect(box).toHaveValue('12.');
    expect(last()?.[0]?.weight).toBe('120');
  });

  it.each([
    { name: 'too many reps', change: { reps: '100' }, says: 'Reps: 1 to 99' },
    { name: 'zero reps', change: { reps: '0' }, says: 'Reps: 1 to 99' },
    { name: 'a weight over the most', change: { weight: '10010' }, says: 'Weight: 0 to 1000' },
  ])('says $name on send, and sends nothing', async ({ change, says }) => {
    const { onSubmit } = setup([{ ...squat, ...change }]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(says)).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('sends when what is left empty is not required', async () => {
    const { onSubmit } = setup([{ ...squat, reps: '', weight: '' }]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledOnce();
  });
});

describe('a row that opens a list of sets', () => {
  it('is a button on the row until it is opened, which starts the sets from the row', async () => {
    const { last } = setup([squat]);
    expect(screen.queryByRole('group', { name: 'Set 1' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Each set' }));
    const sets = screen.getAllByRole('group', { name: /^Set \d$/ });
    expect(sets).toHaveLength(2);
    const [firstSet] = sets;
    if (!firstSet) throw new TypeError('no set');
    expect(within(firstSet).getByRole('textbox', { name: 'Set 1 weight' })).toHaveValue('250');
    expect(last()?.[0]?.sets).toEqual([
      { reps: '5', weight: '2500' },
      { reps: '5', weight: '2500' },
    ]);
  });

  it('edits one set, names each set and each remove, and adds up to the most', async () => {
    const { last } = setup([{ ...squat, sets: [{ reps: '5', weight: '2500' }] }]);
    const first = screen.getByRole('group', { name: 'Set 1' });
    const reps = within(first).getByRole('textbox', { name: 'Set 1 reps' });
    await userEvent.clear(reps);
    await userEvent.type(reps, '3');
    expect(last()?.[0]?.sets).toEqual([{ reps: '3', weight: '2500' }]);
    const add = screen.getByRole('button', { name: 'Add a set' });
    await userEvent.click(add);
    await userEvent.click(add);
    expect(screen.getByRole('button', { name: 'Remove set 3' })).toBeVisible();
    expect(add).toBeDisabled();
    expect(screen.getByText('Three sets at most')).toBeVisible();
    expect(last()?.[0]?.sets).toHaveLength(3);
  });

  it('removes a set and keeps the others as they were', async () => {
    const { last } = setup([
      {
        ...squat,
        sets: [
          { reps: '5', weight: '2500' },
          { reps: '4', weight: '2500' },
          { reps: '3', weight: '2500' },
        ],
      },
    ]);
    await userEvent.click(screen.getByRole('button', { name: 'Remove set 2' }));
    expect(last()?.[0]?.sets.map((set) => set.reps)).toEqual(['5', '3']);
  });

  it('clears the sets when it is closed', async () => {
    const { last } = setup([{ ...squat, sets: [{ reps: '5', weight: '2500' }] }]);
    await userEvent.click(screen.getByRole('button', { name: 'Same every set' }));
    expect(last()?.[0]?.sets).toEqual([]);
    expect(screen.getByRole('button', { name: 'Each set' })).toBeVisible();
  });

  it('checks each set by its own rules when sent', async () => {
    const { onSubmit } = setup([{ ...squat, sets: [{ reps: '500', weight: '2500' }] }]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findAllByText('Reps: 1 to 99')).not.toHaveLength(0);
    expect(onSubmit).not.toHaveBeenCalled();
  });
});

describe('a duration in a group row', () => {
  it('shows held seconds as minutes and seconds', () => {
    setup([{ ...squat, time: '541' }]);
    expect(screen.getByRole('textbox', { name: 'Time' })).toHaveValue('9:01');
  });

  it.each([
    { name: 'minutes and seconds as seconds', typed: '9:01', held: '541' },
    { name: 'plain digits as seconds', typed: '90', held: '90' },
    { name: 'nothing as empty', typed: '', held: '' },
  ])('holds $name', async ({ typed, held }) => {
    const { last } = setup([{ ...squat, time: '60' }]);
    const box = screen.getByRole('textbox', { name: 'Time' });
    await userEvent.clear(box);
    if (typed !== '') await userEvent.type(box, typed);
    expect(box).toHaveValue(typed);
    expect(last()?.[0]?.time).toBe(held);
  });

  it.each([
    { name: 'words', time: 'soon', says: 'Type minutes and seconds, like 9:01' },
    { name: 'seconds over 59', time: '9:75', says: 'Type minutes and seconds, like 9:01' },
    { name: 'more than the most', time: '3601', says: 'Time: 0:01 to 60:00' },
  ])('says $name is wrong on send, and sends nothing', async ({ time, says }) => {
    const { onSubmit } = setup([{ ...squat, time }]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(says)).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();
  });
});

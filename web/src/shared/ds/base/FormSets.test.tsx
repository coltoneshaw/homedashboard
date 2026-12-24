import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

type Set = Record<'reps' | 'weight', string>;
type Lift = Record<'name' | 'reps' | 'weight' | 'time', string> & { sets: Set[] };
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
    { name: 'a zero as "0", not empty (body weight is 0)', typed: '0', held: '0' },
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

  it('puts the cursor in the next set after a remove, and on Add after the last', async () => {
    setup([
      {
        ...squat,
        sets: [
          { reps: '5', weight: '2500' },
          { reps: '4', weight: '2500' },
          { reps: '3', weight: '2500' },
        ],
      },
    ]);
    await userEvent.click(screen.getByRole('button', { name: 'Remove set 1' }));
    expect(screen.getByRole('textbox', { name: 'Set 1 reps' })).toHaveFocus();
    await userEvent.click(screen.getByRole('button', { name: 'Remove set 2' }));
    expect(screen.getByRole('button', { name: 'Add a set' })).toHaveFocus();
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

  it('shows held seconds past an hour as hours, minutes and seconds', () => {
    setup([{ ...squat, time: '3725' }]);
    expect(screen.getByRole('textbox', { name: 'Time' })).toHaveValue('1:02:05');
  });

  it.each([
    { typed: '45', drawn: '0:45' },
    { typed: '90', drawn: '1:30' },
    { typed: '3725', drawn: '1:02:05' },
    { typed: '9:01', drawn: '9:01' },
  ])('draws $typed as $drawn when the box is left', async ({ typed, drawn }) => {
    const { last } = setup([{ ...squat, time: '60' }]);
    const box = screen.getByRole('textbox', { name: 'Time' });
    await userEvent.clear(box);
    await userEvent.type(box, typed);
    await userEvent.tab();
    expect(box).toHaveValue(drawn);
    expect(last()?.[0]?.time).toBe(String(typed.includes(':') ? 541 : Number(typed)));
  });

  it.each([
    { name: 'minutes and seconds as seconds', typed: '9:01', held: '541' },
    { name: 'hours, minutes and seconds as seconds', typed: '1:02:05', held: '3725' },
    { name: 'minutes past 59 as seconds', typed: '75:00', held: '4500' },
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
    { name: 'more than the most', time: '3601', says: 'Time: 0:01 to 1:00:00' },
  ])('says $name is wrong on send, and sends nothing', async ({ time, says }) => {
    const { onSubmit } = setup([{ ...squat, time }]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(says)).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();
  });
});

describe('a field of a set that follows the row', () => {
  it('is asked only when its isShown, given the set and the row, says so', () => {
    const onlyForSquat: readonly FormField<Workout>[] = [
      {
        kind: 'group',
        key: 'lifts',
        label: 'Lifts',
        rowName: 'lift',
        addLabel: 'Add a lift',
        max: 2,
        maxNote: 'Two lifts at most',
        blank,
        fields: [
          { kind: 'text', key: 'name', label: 'Lift' },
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
            fields: [
              { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
              {
                kind: 'amount',
                key: 'weight',
                label: 'Weight',
                min: 0,
                max: 1000,
                isShown: (_set, row) => row.name === 'Squat',
              },
            ],
          },
        ],
      },
    ];
    function Sample({ name }: { name: string }) {
      const [draft, setDraft] = useState<Workout>({
        lifts: [{ ...blank, name, sets: [{ reps: '5', weight: '' }] }],
      });
      return <Form fields={onlyForSquat} value={draft} onChange={setDraft} onSubmit={vi.fn()} />;
    }
    const { unmount } = renderUi(<Sample name="Squat" />);
    expect(screen.getByRole('textbox', { name: 'Set 1 weight' })).toBeVisible();
    unmount();
    renderUi(<Sample name="Pull-up" />);
    expect(screen.queryByRole('textbox', { name: 'Set 1 weight' })).not.toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Set 1 reps' })).toBeVisible();
  });
});

describe('an amount at a scale of a hundred, and what is pasted', () => {
  const miles: readonly FormField<Workout>[] = [
    {
      kind: 'group',
      key: 'lifts',
      label: 'Runs',
      rowName: 'run',
      addLabel: 'Add a run',
      max: 2,
      maxNote: 'Two runs at most',
      blank,
      fields: [
        {
          kind: 'amount',
          key: 'weight',
          label: 'Distance',
          min: 0,
          max: 100,
          unit: 'mi',
          scale: 100,
        },
      ],
    },
  ];

  function run() {
    const seen: Workout[] = [];
    function Sample() {
      const [draft, setDraft] = useState<Workout>({ lifts: [{ ...blank, weight: '' }] });
      seen.push(draft);
      return <Form fields={miles} value={draft} onChange={setDraft} onSubmit={vi.fn()} />;
    }
    renderUi(<Sample />);
    return () => seen.at(-1)?.lifts[0]?.weight;
  }

  it.each([
    { name: 'a decimal held in hundredths', typed: '1.15', held: '115' },
    { name: 'a third decimal cut as it is typed', typed: '1.159', held: '115' },
  ])('holds $name', async ({ typed, held }) => {
    const last = run();
    const box = screen.getByRole('textbox', { name: 'Distance' });
    await userEvent.type(box, typed);
    expect(last()).toBe(held);
  });

  it.each([{ name: 'a comma as a decimal point', pasted: '2,5', held: '250' }])(
    'reads $name',
    async ({ pasted, held }) => {
      const last = run();
      const box = screen.getByRole('textbox', { name: 'Distance' });
      await userEvent.click(box);
      await userEvent.paste(pasted);
      expect(last()).toBe(held);
    },
  );
});

describe('words and choices in a set', () => {
  it('are named by their set and their label, with no label drawn', () => {
    const named: readonly FormField<Workout>[] = [
      {
        kind: 'group',
        key: 'lifts',
        label: 'Lifts',
        rowName: 'lift',
        addLabel: 'Add a lift',
        max: 2,
        maxNote: 'Two lifts at most',
        blank,
        fields: [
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
            fields: [
              { kind: 'text', key: 'reps', label: 'Note' },
              { kind: 'select', key: 'weight', label: 'Side', options: ['Left', 'Right'] },
            ],
          },
        ],
      },
    ];
    function Sample() {
      const [draft, setDraft] = useState<Workout>({
        lifts: [{ ...blank, sets: [{ reps: 'slow', weight: 'Left' }] }],
      });
      return <Form fields={named} value={draft} onChange={setDraft} onSubmit={vi.fn()} />;
    }
    renderUi(<Sample />);
    expect(screen.getByRole('textbox', { name: 'Set 1 note' })).toHaveValue('slow');
    expect(screen.getByRole('combobox', { name: 'Set 1 side' })).toHaveValue('Left');
  });
});

describe('a pasted comma that could mean two things', () => {
  it.each([
    { name: 'a thousands mark at scale 100', pasted: '1,250', label: 'Distance', scale100: true },
    { name: 'two commas', pasted: '1,250,000', label: 'Distance', scale100: true },
    { name: 'a thousands mark in a whole number', pasted: '1,250', label: 'Reps', scale100: false },
  ])('refuses $name and holds nothing', async ({ pasted, label }) => {
    const seen: Lift[] = [];
    const both: readonly FormField<Workout>[] = [
      {
        kind: 'group',
        key: 'lifts',
        label: 'Lifts',
        rowName: 'lift',
        addLabel: 'Add a lift',
        max: 2,
        maxNote: 'Two at most',
        blank,
        fields: [
          { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
          { kind: 'amount', key: 'weight', label: 'Distance', min: 0, max: 100, scale: 100 },
        ],
      },
    ];
    function Sample() {
      const [draft, setDraft] = useState<Workout>({ lifts: [{ ...blank }] });
      seen.push(...draft.lifts);
      return <Form fields={both} value={draft} onChange={setDraft} onSubmit={vi.fn()} />;
    }
    renderUi(<Sample />);
    await userEvent.click(screen.getByRole('textbox', { name: label }));
    await userEvent.paste(pasted);
    expect(await screen.findByText('Use a point for a decimal: 1.25')).toBeVisible();
    expect(seen.every((lift) => lift.reps === '' && lift.weight === '')).toBe(true);
  });
});

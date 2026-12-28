import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

type Step = Record<'text' | 'days' | 'time', string>;
interface Plan {
  cook: string;
  steps: Step[];
}

const blank: Step = { text: '', days: '0', time: '' };

function fieldsFor(max: number): readonly FormField<Plan>[] {
  return [
    { kind: 'text', key: 'cook', label: 'Cook' },
    {
      kind: 'group',
      key: 'steps',
      label: 'Get-ahead steps',
      description: 'Shown on the days before.',
      rowName: 'step',
      addLabel: 'Add a step',
      blank,
      max,
      maxNote: 'Three steps at most',
      fields: [
        { kind: 'text', key: 'text', label: 'What to do', isRequired: true },
        { kind: 'select', key: 'days', label: 'Days before', options: ['0', '1', '2'] },
        { kind: 'time', key: 'time', label: 'Time of day' },
      ],
    },
  ];
}

function setup(steps: Step[], max = 3) {
  const onSubmit = vi.fn();
  const seen: Plan[] = [];
  function Sample() {
    const [draft, setDraft] = useState<Plan>({ cook: 'Jo', steps });
    seen.push(draft);
    return <Form fields={fieldsFor(max)} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
  }
  renderUi(<Sample />);
  return { onSubmit, last: () => seen.at(-1) };
}

const two: Step[] = [
  { text: 'Thaw the chicken', days: '1', time: '' },
  { text: 'Make the sauce', days: '0', time: '' },
];

describe('a repeated group in a Form', () => {
  it('draws a heading, its quiet line and one named group of fields for each row', () => {
    setup(two);
    const group = screen.getByRole('group', { name: 'Get-ahead steps' });
    expect(within(group).getByText('Shown on the days before.')).toBeVisible();
    for (const [index, text] of ['Thaw the chicken', 'Make the sauce'].entries()) {
      const row = within(group).getByRole('group', { name: `Step ${String(index + 1)}` });
      expect(within(row).getByRole('textbox', { name: /What to do/ })).toHaveValue(text);
      expect(
        within(group).getByRole('button', { name: `Remove step ${String(index + 1)}` }),
      ).toBeVisible();
    }
  });

  it('adds a blank row after the last, with the cursor in its first field', async () => {
    const { last } = setup(two);
    await userEvent.click(screen.getByRole('button', { name: 'Add a step' }));
    const row = screen.getByRole('group', { name: 'Step 3' });
    const first = within(row).getByRole('textbox', { name: /What to do/ });
    expect(first).toHaveValue('');
    expect(first).toHaveFocus();
    expect(last()?.steps).toHaveLength(3);
    expect(last()?.steps[2]).toEqual(blank);
  });

  it.each([
    { remove: 1, left: ['Make the sauce'] },
    { remove: 2, left: ['Thaw the chicken'] },
  ])('removes step $remove and leaves the others in order', async ({ remove, left }) => {
    const { last } = setup(two);
    await userEvent.click(screen.getByRole('button', { name: `Remove step ${String(remove)}` }));
    expect(last()?.steps.map((step) => step.text)).toEqual(left);
    expect(screen.queryByRole('group', { name: 'Step 2' })).toBeNull();
  });

  it('turns the add off at the most and says so', async () => {
    setup(two, 2);
    expect(screen.getByRole('button', { name: 'Add a step' })).toBeDisabled();
    expect(screen.getByText('Three steps at most')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Remove step 1' }));
    expect(screen.getByRole('button', { name: 'Add a step' })).toBeEnabled();
    expect(screen.queryByText('Three steps at most')).toBeNull();
  });

  it('checks each row by its own rules and says which row is wrong only after a try', async () => {
    const { onSubmit } = setup([...two.slice(0, 1), { ...blank }]);
    expect(screen.queryByText('What to do is needed')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    const bad = screen.getByRole('group', { name: 'Step 2' });
    expect(within(bad).getByText('What to do is needed')).toBeVisible();
    expect(
      within(screen.getByRole('group', { name: 'Step 1' })).queryByText(/is needed/),
    ).toBeNull();
    expect(onSubmit).not.toHaveBeenCalled();
    await userEvent.type(within(bad).getByRole('textbox', { name: /What to do/ }), 'Set the table');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('keeps the other fields when a row changes, and sends the rows as a list', async () => {
    const { onSubmit } = setup(two);
    await userEvent.type(
      within(screen.getByRole('group', { name: 'Step 2' })).getByRole('textbox', {
        name: /What to do/,
      }),
      '!',
    );
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith({
      cook: 'Jo',
      steps: [two[0], { ...two[1], text: 'Make the sauce!' }],
    });
  });

  it('tabs through a row, its remove button, the next row, then the add', async () => {
    setup(two);
    await userEvent.click(screen.getByRole('textbox', { name: 'Cook' }));
    const order: string[] = [];
    for (let at = 0; at < 9; at += 1) {
      await userEvent.tab();
      const active = document.activeElement;
      order.push(active?.getAttribute('aria-label') ?? active?.textContent ?? '');
    }
    expect(order).toContain('Remove step 1');
    expect(order.indexOf('Remove step 1')).toBeLessThan(order.indexOf('Remove step 2'));
    expect(order.indexOf('Remove step 2')).toBeLessThan(order.indexOf('Add a step'));
  });

  it('lays a row out by its own width: stacked when narrow, side by side when wide', () => {
    setup(two);
    const grid = screen
      .getByRole('group', { name: 'Step 1' })
      .querySelector('.mantine-SimpleGrid-root');
    const own = [...(grid?.classList ?? [])].find((name) => name.startsWith('__m__'));
    // Mantine writes the columns for this grid as variables of its own container: one by
    // default, two from 24rem and the row's fields (here three) from 40rem.
    const rule = [...document.querySelectorAll('style')]
      .map((sheet) => sheet.textContent)
      .find((text) => text.includes(`.${own ?? ''}{`));
    expect(rule).toContain('--sg-cols:1;');
    expect(rule).toMatch(/@container[^{]*\(min-width: 24rem\)\{[^}]*--sg-cols:2;/);
    expect(rule).toMatch(/@container[^{]*\(min-width: 40rem\)\{[^}]*--sg-cols:3;/);
  });

  it('keeps what was typed, and the cursor, in a row that moves up when one above it goes', async () => {
    setup(two);
    const second = within(screen.getByRole('group', { name: 'Step 2' })).getByRole('textbox', {
      name: /What to do/,
    });
    await userEvent.type(second, '!');
    await userEvent.click(screen.getByRole('button', { name: 'Remove step 1' }));
    const now = within(screen.getByRole('group', { name: 'Step 1' })).getByRole('textbox', {
      name: /What to do/,
    });
    expect(now).toBe(second);
    expect(now).toHaveValue('Make the sauce!');
    expect(now).toHaveFocus();
  });

  it('puts the cursor on the row that took its place after a remove', async () => {
    setup(two);
    await userEvent.click(screen.getByRole('button', { name: 'Remove step 1' }));
    const first = within(screen.getByRole('group', { name: 'Step 1' })).getByRole('textbox', {
      name: /What to do/,
    });
    expect(first).toHaveFocus();
  });

  it('puts the cursor on the add button when the last row goes', async () => {
    setup(two);
    await userEvent.click(screen.getByRole('button', { name: 'Remove step 2' }));
    expect(screen.getByRole('button', { name: 'Add a step' })).toHaveFocus();
  });

  it('ties the most to the add button', () => {
    setup(two, 2);
    const note = screen.getByText('Three steps at most');
    expect(screen.getByRole('button', { name: 'Add a step' })).toHaveAttribute(
      'aria-describedby',
      note.id,
    );
  });

  it("forgets a removed row's mistake, and saves", async () => {
    const { onSubmit } = setup([...two.slice(0, 1), { ...blank }]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(screen.getByText('What to do is needed')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Remove step 2' }));
    expect(screen.queryByText('What to do is needed')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('saves a group with no rows', async () => {
    const { onSubmit } = setup([]);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith({ cook: 'Jo', steps: [] });
  });
});

type Lift = Record<'name' | 'sets' | 'reps' | 'weight', string>;
interface Workout {
  lifts: Lift[];
}

function liftFields(unit: string): readonly FormField<Workout>[] {
  return [
    {
      kind: 'group',
      key: 'lifts',
      label: 'Lifts',
      rowName: 'lift',
      addLabel: 'Add a lift',
      blank: { name: '', sets: '', reps: '', weight: '' },
      max: 5,
      maxNote: 'Five lifts at most',
      fields: [
        { kind: 'text', key: 'name', label: 'Lift' },
        { kind: 'amount', key: 'sets', label: 'Sets', min: 1, max: 20 },
        { kind: 'amount', key: 'reps', label: 'Reps', min: 0, max: 100 },
        { kind: 'amount', key: 'weight', label: 'Weight', min: 0, max: 3000, unit },
      ],
    },
  ];
}

describe('a repeated group with numbers in its row', () => {
  // A lift's name and its remove share the top line; its sets, reps and weight
  // go under it across the whole row, wrapping only when one would lose room for its value.
  it.each([
    { name: 'a lift', isLift: true, wide: ['Lift'], numbers: ['Sets', 'Reps', 'Weight'] },
    { name: 'a step with no numbers', isLift: false, wide: [], numbers: [] },
  ])('$name: numbers share a row', ({ isLift, wide, numbers }) => {
    if (isLift) {
      const lift = { name: 'Squat', sets: '3', reps: '5', weight: '100' };
      renderUi(
        <Form
          fields={liftFields('lb')}
          value={{ lifts: [lift] }}
          onChange={() => undefined}
          onSubmit={() => undefined}
        />,
      );
    } else setup(two.slice(0, 1));
    const row = screen.getByRole('group', { name: isLift ? 'Lift 1' : 'Step 1' });
    const head = row.querySelector<HTMLElement>('[data-head]');
    expect(head ? [head.querySelector('label')?.textContent] : []).toEqual(wide);
    // The remove sits on the head's line, beside it, not in a column of its own.
    if (isLift) {
      expect(head?.nextElementSibling?.nextElementSibling).toContainElement(
        screen.getByRole('button', { name: 'Remove lift 1' }),
      );
    }
    const line = head?.nextElementSibling;
    expect(
      line ? [...line.querySelectorAll('label')].map((label) => label.textContent) : [],
    ).toEqual(numbers);
  });

  // The unit inside a number field is as wide as its letters, so 'min' does not
  // touch More beside it.
  it.each([
    { unit: 'lb', width: 'calc(var(--wall-touch) + 2ch + var(--mantine-spacing-xs))' },
    { unit: 'min', width: 'calc(var(--wall-touch) + 3ch + var(--mantine-spacing-xs))' },
  ])('the unit $unit has room for its letters', ({ unit, width }) => {
    renderUi(
      <Form
        fields={liftFields(unit)}
        value={{ lifts: [{ name: 'Plank', sets: '3', reps: '1', weight: '' }] }}
        onChange={() => undefined}
        onSubmit={() => undefined}
      />,
    );
    expect(screen.getByText(unit)).toBeVisible();
    const slot = screen
      .getByRole('textbox', { name: 'Weight' })
      .closest<HTMLElement>('[style*="--input-right-section-width"]');
    expect(slot?.style.getPropertyValue('--input-right-section-width')).toBe(width);
  });
});

import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { repeat } from '@/test/wireFixtures';
import { Form } from './Form';
import type { FormField } from './Form';
import type { Repeat } from './repeat';

interface Job {
  startsOn: string;
  repeat: Repeat | null;
}

const last: { saved: Repeat | null } = { saved: null };

function JobForm({ isAnyDay }: { isAnyDay: boolean }) {
  const [draft, setDraft] = useState<Job>({ startsOn: '2027-01-04', repeat: null });
  const fields: readonly FormField<Job>[] = [
    {
      kind: 'repeat',
      key: 'repeat',
      label: 'How often',
      start: (job) => job.startsOn,
      isAnyDay,
    },
  ];
  return (
    <Form
      fields={fields}
      value={draft}
      onChange={(next) => {
        last.saved = next.repeat;
        setDraft(next);
      }}
      onSubmit={() => undefined}
      submitLabel="Save"
    />
  );
}

async function choose(name: string) {
  await userEvent.click(screen.getByRole('combobox', { name: 'How often' }));
  await userEvent.click(await screen.findByRole('option', { name, hidden: true }));
}

describe('RepeatInput', () => {
  beforeEach(() => {
    last.saved = null;
  });

  it.each<[string, Repeat | null]>([
    ['Every day', repeat({ every: 'day', interval: 1 })],
    ['Every weekday', repeat({ every: 'week', interval: 1, weekdays: 31 })],
    ['Every week (any day)', repeat({ every: 'week', interval: 1 })],
    ['Every month (any day)', repeat({ every: 'month', interval: 1 })],
    [
      'Every month on the first Monday',
      repeat({ every: 'month', interval: 1, nth: 1, weekday: 1 }),
    ],
    ['Every year on Jan 4', repeat({ every: 'year', interval: 1 })],
  ])('sets %s from the short list', async (name, rule) => {
    renderUi(<JobForm isAnyDay />);
    await choose(name);
    expect(last.saved).toEqual(rule);
    expect(screen.getByRole('combobox', { name: 'How often' })).toHaveValue(name);
  });

  it('offers no any day rows on an event', async () => {
    renderUi(<JobForm isAnyDay={false} />);
    await userEvent.click(screen.getByRole('combobox', { name: 'How often' }));
    expect(
      await screen.findByRole('option', { name: 'Every week on Monday', hidden: true }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'Every week (any day)', hidden: true })).toBeNull();
    expect(
      screen.queryByRole('option', { name: 'Every month (any day)', hidden: true }),
    ).toBeNull();
  });

  it('builds a custom rule, reads it back as it changes and shows it once saved', async () => {
    renderUi(<JobForm isAnyDay />);
    await choose('Custom');
    const dialog = await screen.findByRole('dialog', { name: 'Custom' });
    expect(within(dialog).getByText('Every week on Monday')).toBeInTheDocument();
    const count = within(dialog).getByRole('textbox', { name: 'How many' });
    await userEvent.clear(count);
    await userEvent.type(count, '2');
    await userEvent.click(within(dialog).getByRole('checkbox', { name: 'Thursday' }));
    await userEvent.click(within(dialog).getByRole('radio', { name: 'After' }));
    expect(within(dialog).getByText('Every 2 weeks on Mon, Thu, 10 times')).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(last.saved).toEqual({ every: 'week', interval: 2, weekdays: 9, count: 10 });
    expect(screen.getByRole('combobox', { name: 'How often' })).toHaveValue(
      'Every 2 weeks on Mon, Thu, 10 times',
    );
  });

  it('asks for the last day before it saves an end on a day', async () => {
    renderUi(<JobForm isAnyDay />);
    await choose('Custom');
    const dialog = await screen.findByRole('dialog', { name: 'Custom' });
    await userEvent.click(within(dialog).getByRole('radio', { name: 'Month' }));
    expect(within(dialog).getByRole('radio', { name: 'Day 4' })).toHaveAttribute(
      'aria-checked',
      'true',
    );
    await userEvent.click(within(dialog).getByRole('radio', { name: 'On a day' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(within(dialog).getByText('Pick the last day')).toBeInTheDocument();
    expect(last.saved).toBeNull();
  });
});

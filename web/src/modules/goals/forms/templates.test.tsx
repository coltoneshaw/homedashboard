import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalNew } from '@/lib/wire';
import { defineGoalTemplate, defineModule } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderUi';
import {
  goalChoice,
  goalDetail,
  goalType,
  goalTypeField,
  goalTypeList,
  goalUnit,
} from '@/test/wireFixtures';
import { goalsModule } from '../module';

const user = userEvent.setup({ delay: null });

const handType = goalType({ unit: goalUnit({ label: 'books' }) });
const offer = goalType({
  key: 'tracker.saving',
  label: 'Saved this month',
  module: 'tracker',
  hand: 'none',
  fields: [goalTypeField({ key: 'account', label: 'Account' })],
});

const tracker = defineModule({
  id: 'tracker',
  name: 'Tracker',
  goalTemplates: [
    defineGoalTemplate({
      id: 'tracker.save-up',
      name: 'Save for something',
      blurb: 'Watch an account grow.',
      type: 'tracker.saving',
      form: {
        frame: 'by_date',
        title: 'Save up',
        targetMilli: 500_000,
        dueInDays: 30,
        picked: { account: ['a2'] },
      },
      board: [],
    }),
    defineGoalTemplate({
      id: 'tracker.weekly',
      name: 'A weekly limit',
      blurb: 'Keep it under a limit each week.',
      type: 'tracker.limit',
      form: { frame: 'repeating', period: 'week' },
      board: [],
    }),
  ],
});

function show(types = [handType, offer], who: 'parent' | 'kid' | 'wall' = 'parent') {
  const made: GoalNew[] = [];
  renderModule(goalsModule, {
    at: '/goals',
    who,
    beside: [tracker],
    api: {
      ...goalsStubs(),
      'GET /goal-types': () => goalTypeList({ types }),
      'GET /goal-types/{key}/fields/{field}/choices': () => ({
        choices: [
          goalChoice({ value: 'a1', label: 'Everyday' }),
          goalChoice({ value: 'a2', label: 'Holiday' }),
        ],
      }),
      'POST /goals': ({ body }: { body: GoalNew }) => {
        made.push(body);
        return goalDetail();
      },
    },
  });
  return made;
}

async function openDialog() {
  await user.click(await screen.findByRole('button', { name: 'Add goal' }));
  return screen.findByRole('dialog', { name: 'Add goal' });
}

describe('Add goal from a template', () => {
  it('offers only the templates whose type the reader is offered', async () => {
    show();
    const dialog = await openDialog();
    const start = await within(dialog).findByLabelText('Start from');
    expect(
      within(start)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['A blank goal', 'Save for something']);
  });

  it('asks nothing when no template is offered', async () => {
    show([handType]);
    const dialog = await openDialog();
    await within(dialog).findByLabelText('Kind');
    expect(within(dialog).queryByLabelText('Start from')).toBeNull();
  });

  it('fills the form in from the template, which the parent may still change', async () => {
    const made = show();
    const dialog = await openDialog();
    await user.selectOptions(
      await within(dialog).findByLabelText('Start from'),
      'Save for something',
    );
    expect(within(dialog).getByText('Watch an account grow.')).toBeVisible();
    expect(within(dialog).getByLabelText('Kind')).toHaveValue('tracker.saving');
    expect(within(dialog).getByRole('textbox', { name: /Goal/ })).toHaveValue('Save up');
    expect(within(dialog).getByRole('textbox', { name: /Target/ })).toHaveValue('500');
    expect(await within(dialog).findByLabelText(/Account/)).toHaveValue('a2');
    // A day count is counted from today (the test clock is Dec 14 2026).
    expect(within(dialog).getByLabelText(/By when/)).toHaveDisplayValue(/2027|Jan/);
    await user.clear(within(dialog).getByRole('textbox', { name: /Target/ }));
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '800');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    await waitFor(() => {
      expect(made).toHaveLength(1);
    });
    expect(made[0]).toMatchObject({
      title: 'Save up',
      typeKey: 'tracker.saving',
      frame: 'by_date',
      dueOn: '2027-01-13',
      targetMilli: 800_000,
      picked: { account: ['a2'] },
    });
  });

  it('keeps what was typed when the blank goal is chosen again', async () => {
    show();
    const dialog = await openDialog();
    const start = await within(dialog).findByLabelText('Start from');
    await user.selectOptions(start, 'Save for something');
    await user.selectOptions(start, 'A blank goal');
    expect(within(dialog).getByRole('textbox', { name: /Goal/ })).toHaveValue('Save up');
    expect(within(dialog).queryByText('Watch an account grow.')).toBeNull();
  });

  // The server lists a parents-only type to a parent alone; a template for it follows that list.
  it('offers the wall with nobody on it no template of a parents-only type', async () => {
    show([handType], 'wall');
    const dialog = await openDialog();
    await within(dialog).findByLabelText('Kind');
    expect(within(dialog).queryByLabelText('Start from')).toBeNull();
  });

  it('gives a kid no Add goal, so no template either', async () => {
    show([handType], 'kid');
    expect(await screen.findByRole('heading', { name: 'Goals' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Add goal' })).toBeNull();
  });
});

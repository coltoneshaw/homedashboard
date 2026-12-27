import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { GoalDetail } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  goalCan,
  goalChoice,
  goalDetail,
  goalSourceState,
  goalType,
  goalTypeField,
  goalTypeList,
} from '@/test/wireFixtures';
import { goalsStubs } from '@/test/goalsHousehold';
import { GoalFormDialog } from '../forms/GoalFormDialog';

const user = userEvent.setup({ delay: null });

const offer = goalType({
  key: 'tracker.saving',
  label: 'Saved this month',
  module: 'tracker',
  fields: [goalTypeField({ key: 'account', label: 'Account' })],
});

type Source = NonNullable<GoalDetail['source']>;

const followed = (source: Partial<Source>, canManage = true, typeKey = offer.key): GoalDetail => ({
  ...goalDetail(),
  typeKey,
  state: 'active',
  can: goalCan({ canManage }),
  source: goalSourceState(source),
});

function show(goal: GoalDetail) {
  stubApi({
    ...goalsStubs(),
    'GET /goal-types': () => goalTypeList({ types: [offer] }),
    'GET /goal-types/{key}/fields/{field}/choices': () => ({
      choices: [
        goalChoice({ value: 'a1', label: 'Everyday' }),
        goalChoice({ value: 'a2', label: 'Holiday' }),
      ],
    }),
  });
  renderUi(<GoalFormDialog isOpen goal={goal} onClose={vi.fn()} />);
}

describe('Edit goal on a goal that follows a number', () => {
  it.each([
    {
      name: 'reading well: the number and what was picked',
      goal: followed({ state: 'ok', picked: { account: ['a2'] } }),
      shown: ['Saved this month · Holiday'],
      canPickAgain: false,
    },
    {
      name: 'what it counted is gone, for a parent',
      goal: followed({ state: 'missing', picked: { account: ['gone'] } }),
      shown: ['Saved this month', 'What it counts is gone'],
      canPickAgain: true,
    },
    {
      name: 'what it counted is gone, for a reader who may not change it',
      goal: followed({ state: 'missing' }, false),
      shown: ['What it counts is gone'],
      canPickAgain: false,
    },
    {
      name: 'some of it is gone',
      goal: followed({ state: 'partial' }),
      shown: ['Some of what it counts is gone'],
      canPickAgain: false,
    },
    {
      name: 'its module is off, so the offer is not listed',
      goal: followed({ state: 'paused', module: 'fitness' }, true, 'fitness.miles'),
      shown: ['Fitness', 'Paused while its screen is off'],
      canPickAgain: false,
    },
  ])('$name', async ({ goal, shown, canPickAgain }) => {
    show(goal);
    expect(await screen.findByText('Follows')).toBeVisible();
    for (const words of shown) expect(await screen.findByText(words)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Pick again' }) !== null).toBe(canPickAgain);
  });

  it('opens Pick again from Edit goal', async () => {
    show(followed({ state: 'missing' }));
    await user.click(await screen.findByRole('button', { name: 'Pick again' }));
    expect(await screen.findByRole('dialog', { name: 'Pick again' })).toBeVisible();
  });

  it('says nothing for a goal that follows nothing', async () => {
    show({ ...goalDetail(), state: 'active' });
    expect(await screen.findByRole('dialog', { name: 'Edit goal' })).toBeVisible();
    expect(screen.queryByText('Follows')).toBeNull();
  });
});

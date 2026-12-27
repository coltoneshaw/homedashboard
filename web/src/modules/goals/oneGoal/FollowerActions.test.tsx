import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalChange, GoalDetail } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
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
import { FollowerActions } from './FollowerActions';

const user = userEvent.setup({ delay: null });

const offer = goalType({
  key: 'tracker.saving',
  label: 'Saved this month',
  module: 'tracker',
  hand: 'none',
  fields: [goalTypeField({ key: 'account', label: 'Account' })],
});

type Source = NonNullable<GoalDetail['source']>;

const followed = (source: Partial<Source>, overrides: Partial<GoalDetail> = {}): GoalDetail => ({
  ...goalDetail(),
  typeKey: 'tracker.saving',
  state: 'active',
  source: goalSourceState(source),
  ...overrides,
});

function show(goal: GoalDetail, isManaged = true, patch?: () => Response | GoalDetail) {
  const sent: { id: string | undefined; body: GoalChange }[] = [];
  stubApi({
    ...goalsStubs(),
    'GET /goal-types': () => goalTypeList({ types: [offer] }),
    'GET /goal-types/{key}/fields/{field}/choices': () => ({
      choices: [
        goalChoice({ value: 'a1', label: 'Everyday' }),
        goalChoice({ value: 'a2', label: 'Holiday' }),
      ],
    }),
    'PATCH /goals/{id}': ({ path, body }: { path: Record<string, string>; body: GoalChange }) => {
      sent.push({ id: path['id'], body });
      return patch ? patch() : goal;
    },
  });
  renderUi(<FollowerActions goal={goal} isManaged={isManaged} />);
  return sent;
}

describe('FollowerActions', () => {
  it.each([
    {
      name: 'what it followed is gone and nothing is logged by hand',
      goal: followed({ state: 'missing' }),
      shown: ['Pick again', 'Log by hand'],
    },
    { name: 'it reads well', goal: followed({}), shown: ['Log by hand'] },
    { name: 'part of it is gone', goal: followed({ state: 'partial' }), shown: ['Log by hand'] },
    { name: 'its screen is off', goal: followed({ state: 'paused' }), shown: ['Log by hand'] },
    {
      name: 'it is gone and hand entries are taken',
      goal: followed({ state: 'missing', hand: 'beside' }),
      shown: ['Pick again'],
    },
    { name: 'hand entries are taken', goal: followed({ hand: 'beside' }), shown: [] },
    {
      name: 'no screen offers it and it may switch to hand',
      goal: followed({ state: 'retired' }, { can: goalCan({ canSwitchToHand: true }) }),
      shown: ['Log by hand'],
    },
    {
      name: 'no screen offers it and its entries would lose their meaning',
      goal: followed({ state: 'retired' }),
      shown: [],
    },
    {
      name: 'no screen offers it, hand entries are taken, and it may switch',
      goal: followed(
        { state: 'retired', hand: 'beside' },
        { can: goalCan({ canSwitchToHand: true }) },
      ),
      shown: ['Log by hand'],
    },
    {
      name: 'the goal is closed',
      goal: followed({ state: 'missing' }, { state: 'closed' }),
      shown: [],
    },
    {
      name: 'it follows nothing',
      goal: { ...goalDetail(), state: 'active' as const },
      shown: [],
    },
  ])('shows for a parent when $name: $shown', async ({ goal, shown }) => {
    show(goal);
    await waitFor(() => {
      expect(screen.queryAllByRole('button').map((button) => button.textContent)).toEqual(shown);
    });
  });

  it('shows nothing to a reader the server did not give the change to', async () => {
    show(followed({ state: 'missing' }), false);
    await new Promise((done) => {
      setTimeout(done, 50);
    });
    expect(screen.queryAllByRole('button')).toHaveLength(0);
  });

  it('asks before it takes entries by hand, and says it cannot be undone', async () => {
    const sent = show(followed({}));
    await user.click(await screen.findByRole('button', { name: 'Log by hand' }));
    const dialog = await screen.findByRole('dialog', { name: 'Log by hand?' });
    expect(
      within(dialog).getByText(
        'Once on, this goal takes entries by hand too. This cannot be turned off.',
      ),
    ).toBeVisible();
    expect(sent).toHaveLength(0);
    await user.click(within(dialog).getByRole('button', { name: 'Log by hand' }));
    await waitFor(() => {
      expect(sent).toEqual([{ id: '21', body: { hand: 'beside' } }]);
    });
  });

  it('asks before a goal no screen offers is logged by hand, and sends only that', async () => {
    const sent = show(followed({ state: 'retired' }, { can: goalCan({ canSwitchToHand: true }) }));
    await user.click(await screen.findByRole('button', { name: 'Log by hand' }));
    const dialog = await screen.findByRole('dialog', { name: 'Log by hand?' });
    expect(
      within(dialog).getByText(
        'From now on this goal is logged by hand. Every entry stays. This cannot be undone.',
      ),
    ).toBeVisible();
    expect(sent).toHaveLength(0);
    await user.click(within(dialog).getByRole('button', { name: 'Log by hand' }));
    await waitFor(() => {
      expect(sent).toEqual([{ id: '21', body: { toHand: true } }]);
    });
  });

  it('says why in the server own words when it will not take entries by hand', async () => {
    show(followed({}), true, () =>
      refuse(422, 'Only a goal that follows another screen can take entries by hand.'),
    );
    await user.click(await screen.findByRole('button', { name: 'Log by hand' }));
    const dialog = await screen.findByRole('dialog', { name: 'Log by hand?' });
    await user.click(within(dialog).getByRole('button', { name: 'Log by hand' }));
    expect(
      await within(dialog).findByText(
        'Only a goal that follows another screen can take entries by hand.',
      ),
    ).toBeVisible();
  });

  it('picks again from the same fields, says what stays, and sends only the pick', async () => {
    const sent = show(followed({ state: 'missing' }));
    await user.click(await screen.findByRole('button', { name: 'Pick again' }));
    const dialog = await screen.findByRole('dialog', { name: 'Pick again' });
    expect(
      within(dialog).getByText('What is logged so far stays. The new pick counts from today.'),
    ).toBeVisible();
    await user.selectOptions(await within(dialog).findByLabelText(/Account/), 'Holiday');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([{ id: '21', body: { picked: { account: ['a2'] } } }]);
    });
  });

  it('keeps the form and says why when the new pick is refused', async () => {
    show(followed({ state: 'missing' }), true, () =>
      refuse(409, 'Switch that module on to make this goal.'),
    );
    await user.click(await screen.findByRole('button', { name: 'Pick again' }));
    const dialog = await screen.findByRole('dialog', { name: 'Pick again' });
    await user.selectOptions(await within(dialog).findByLabelText(/Account/), 'Holiday');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(
      await within(dialog).findByText('Switch that module on to make this goal.'),
    ).toBeVisible();
    expect(within(dialog).getByLabelText(/Account/)).toHaveValue('a2');
  });
});

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalChange, GoalDetail } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { goalDetail, goalStreak, goalTrack } from '@/test/wireFixtures';
import { StreakAction } from './StreakAction';

const user = userEvent.setup({ delay: null });

const streaking = (count: number, overrides: Partial<GoalDetail> = {}): GoalDetail => ({
  ...goalDetail(),
  state: 'active',
  tracks: [goalTrack({ streak: goalStreak({ count }) })],
  ...overrides,
});

function show(goal: GoalDetail, isManaged = true, patch?: () => Response | GoalDetail) {
  const sent: { id: string | undefined; body: GoalChange }[] = [];
  stubApi({
    ...goalsStubs(),
    'PATCH /goals/{id}': ({ path, body }: { path: Record<string, string>; body: GoalChange }) => {
      sent.push({ id: path['id'], body });
      return patch ? patch() : goal;
    },
  });
  renderUi(<StreakAction goal={goal} isManaged={isManaged} />);
  return sent;
}

describe('StreakAction', () => {
  it.each([
    { name: 'a streak is going', goal: streaking(4), isManaged: true, shown: true },
    { name: 'no streak is going', goal: streaking(0), isManaged: true, shown: false },
    {
      name: 'the goal is closed',
      goal: streaking(4, { state: 'closed' }),
      isManaged: true,
      shown: false,
    },
    { name: 'the reader may not change goals', goal: streaking(4), isManaged: false, shown: false },
  ])('shows $shown when $name', async ({ goal, isManaged, shown }) => {
    show(goal, isManaged);
    await waitFor(() => {
      expect(screen.queryAllByRole('button')).toHaveLength(shown ? 1 : 0);
    });
  });

  it('asks first, says what stays, then starts the streak again', async () => {
    const sent = show(streaking(4));
    await user.click(await screen.findByRole('button', { name: 'Start the streak again' }));
    const dialog = await screen.findByRole('dialog', { name: 'Start the streak again?' });
    expect(
      within(dialog).getByText(
        'The streak counts from today. What was hit before stays in the record.',
      ),
    ).toBeVisible();
    expect(sent).toHaveLength(0);
    await user.click(within(dialog).getByRole('button', { name: 'Start again' }));
    await waitFor(() => {
      expect(sent).toEqual([{ id: '21', body: { isStreakKept: false } }]);
    });
  });

  it('says why in the server own words when it is refused', async () => {
    show(streaking(4), true, () => refuse(403, 'Only a parent can change a goal.'));
    await user.click(await screen.findByRole('button', { name: 'Start the streak again' }));
    const dialog = await screen.findByRole('dialog', { name: 'Start the streak again?' });
    await user.click(within(dialog).getByRole('button', { name: 'Start again' }));
    expect(await within(dialog).findByText('Only a parent can change a goal.')).toBeVisible();
  });
});

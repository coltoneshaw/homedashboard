import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetBoards } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalCan,
  goalDetail,
  goalEntry,
  goalList,
  goalTrack,
  goalTrackCan,
  goalUnit,
} from '@/test/wireFixtures';
import { goalsModule } from './module';

const user = userEvent.setup({ delay: null });

const mine = [goalTrack({ trackId: 11, can: goalTrackCan({ logPersonIds: [1] }) })];

async function tap(name: string) {
  const [first] = await screen.findAllByRole('button', { name });
  if (first) await user.click(first);
}

const logged: unknown[] = [];
const voided: string[] = [];

function api(overrides: Parameters<typeof goal>[0] = {}) {
  const mine = goal({ id: 1, seriesId: 1, title: 'Read twelve books', ...overrides });
  return {
    ...goalsStubs(),
    'GET /goals': () => goalList({ goals: [mine] }),
    'GET /goal-series/{id}': () => goalDetail(mine),
    'POST /goals/{id}/entries': ({ body }: { body: unknown }) => {
      logged.push(body);
      return goalEntry({ id: 77 });
    },
    'DELETE /goal-entries/{id}': ({ path }: { path: Record<string, string> }) => {
      voided.push(path['id'] ?? '');
      return goalEntry({ id: 77, isVoided: true });
    },
  };
}

describe('logging on a goal', () => {
  beforeEach(() => {
    resetBoards();
    logged.length = 0;
    voided.length = 0;
  });

  it.each([
    ['a parent', 'parent' as const, 'Log'],
    ['a kid for their own number', 'kid' as const, 'Log'],
  ])('lets %s log with one tap, and undo it', async (_name, who, label) => {
    renderModule(goalsModule, {
      at: '/goals',
      who,
      api: api({
        unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
        tracks: mine,
      }),
    });
    await tap(label);
    await waitFor(() => {
      expect(logged).toEqual([{ trackId: 11, valueMilli: 1000 }]);
    });
    await user.click(await screen.findByRole('button', { name: 'Undo' }));
    await waitFor(() => {
      expect(voided).toEqual(['77']);
    });
  });

  it('asks how much for an amount', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: api({
        unit: goalUnit({ kind: 'distance', label: 'mi', stepMilli: 1000 }),
        tracks: mine,
      }),
    });
    await tap('Log');
    const field = await screen.findByLabelText(/Amount, mi/);
    await user.clear(field);
    await user.type(field, '5');
    const dialog = await screen.findByRole('dialog');
    await user.click(within(dialog).getByRole('button', { name: 'Log' }));
    await waitFor(() => {
      expect(logged).toEqual([{ trackId: 11, valueMilli: 5000 }]);
    });
  });

  it.each([
    [
      'the bare wall',
      'wall' as const,
      goalTrackCan({ canLog: false, logPersonIds: [] }),
      goalCan(),
    ],
    [
      'a goal that takes no hand entry',
      'parent' as const,
      goalTrackCan(),
      goalCan({ canLogByHand: false }),
    ],
  ])('shows no Log for %s', async (_name, who, trackCan, can) => {
    renderModule(goalsModule, {
      at: '/goals',
      who,
      api: api({ can, tracks: [goalTrack({ can: trackCan })] }),
    });
    expect(await screen.findAllByText('Read twelve books')).not.toHaveLength(0);
    expect(screen.queryByRole('button', { name: 'Log' })).not.toBeInTheDocument();
  });

  it("says the server's refusal in its words", async () => {
    renderModule(goalsModule, {
      at: '/goals',
      who: 'kid',
      api: {
        ...api({ tracks: mine }),
        'POST /goals/{id}/entries': () => refuse(403, 'That number is not yours to log.'),
      },
    });
    await tap('Log');
    expect(await screen.findByText('That number is not yours to log.')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Undo' })).not.toBeInTheDocument();
  });
});

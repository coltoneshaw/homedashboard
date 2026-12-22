import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalEntry,
  goalList,
  goalTrack,
  goalTrackCan,
  goalUnit,
  personList,
  session,
} from '@/test/wireFixtures';
import { MyGoalsFor } from './MyGoalsTile';

const user = userEvent.setup({ delay: null });
const logged: unknown[] = [];
const voided: string[] = [];

const own = goalTrack({ trackId: 11, can: goalTrackCan({ logPersonIds: [1] }) });
const wallTrack = goalTrack({
  trackId: 11,
  can: goalTrackCan({ canLog: false, logPersonIds: [] }),
});

function serve(who: 'parent' | 'kid' | 'wall', track = own) {
  const books = goal({
    id: 1,
    seriesId: 1,
    title: 'Read twelve books',
    unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
    tracks: [track],
  });
  const person = who === 'kid' ? 3 : 1;
  stubApi({
    ...goalsStubs(),
    'GET /session': () =>
      session(
        who === 'wall'
          ? { kind: 'device', canAdmin: false }
          : { kind: 'pin', canAdmin: who === 'parent', personId: person, role: who },
      ),
    'GET /people': () => personList(),
    'GET /goals': () => goalList({ goals: [books] }),
    'POST /goals/{id}/entries': ({ body }) => {
      logged.push(body);
      return goalEntry({ id: 77 });
    },
    'DELETE /goal-entries/{id}': ({ path }) => {
      voided.push(path['id'] ?? '');
      return goalEntry({ id: 77, isVoided: true });
    },
  });
}

describe('logging on My goals', () => {
  beforeEach(() => {
    logged.length = 0;
    voided.length = 0;
  });

  it.each([['parent' as const], ['kid' as const]])(
    'lets a %s log on a goal and undo it',
    async (who) => {
      serve(who);
      renderUi(<MyGoalsFor personId={1} size="2x1" />);
      await user.click(await screen.findByRole('button', { name: 'Log' }));
      await waitFor(() => {
        expect(logged).toEqual([{ trackId: 11, valueMilli: 1000 }]);
      });
      await user.click(await screen.findByRole('button', { name: 'Undo' }));
      await waitFor(() => {
        expect(voided).toEqual(['77']);
      });
    },
  );

  it('shows no Log on the bare wall', async () => {
    serve('wall', wallTrack);
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    expect(await screen.findByText('Read twelve books')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Log' })).not.toBeInTheDocument();
  });

  it("says the server's refusal", async () => {
    serve('kid');
    stubApi({
      ...goalsStubs(),
      'GET /session': () => session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' }),
      'GET /people': () => personList(),
      'GET /goals': () => goalList({ goals: [goal({ tracks: [own] })] }),
      'POST /goals/{id}/entries': () => refuse(403, 'That one is not yours to log.'),
    });
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    await user.click(await screen.findByRole('button', { name: 'Log' }));
    expect(await screen.findByText('That one is not yours to log.')).toBeVisible();
  });
});

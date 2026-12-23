import { fireEvent, screen, waitFor, within } from '@testing-library/react';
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
import type { GoalTrack } from '@/lib/wire';
import { MyGoalsFor } from './MyGoalsTile';

/**
A number nobody owns on its own: shared by those the goal is for.
*/
function withoutPerson(track: GoalTrack): GoalTrack {
  const shared = { ...track };
  delete shared.personId;
  return shared;
}

const user = userEvent.setup({ delay: null });
const logged: unknown[] = [];
const voided: string[] = [];

const own = goalTrack({ trackId: 11, can: goalTrackCan({ logPersonIds: [1] }) });
const wallTrack = goalTrack({
  trackId: 11,
  can: goalTrackCan({ canLog: false, logPersonIds: [] }),
});

const sharedTrack = withoutPerson(
  goalTrack({ trackId: 11, can: goalTrackCan({ canLog: false, logPersonIds: [1, 3] }) }),
);

const sharedBooks = goal({
  id: 1,
  seriesId: 1,
  title: 'Read twelve books',
  unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
  tracks: [sharedTrack],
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

  it('asks who it is on the bare wall, then logs for that person', async () => {
    serve('wall', wallTrack);
    let isSignedIn = false;
    const here = () => (isSignedIn ? { personId: 3, role: 'kid' as const } : {});
    stubApi({
      ...goalsStubs(),
      'GET /session': () => session({ kind: 'device', canAdmin: false, ...here() }),
      'POST /session/face': () => {
        isSignedIn = true;
        return session({ kind: 'device', canAdmin: false, ...here() });
      },
      'GET /people': () => personList(),
      'GET /goals': () => goalList({ goals: [sharedBooks] }),
      'POST /goals/{id}/entries': ({ body }) => {
        logged.push(body);
        return goalEntry({ id: 77 });
      },
    });
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    await user.click(await screen.findByRole('button', { name: 'Log' }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await user.click(within(question).getByText('Fi'));
    await waitFor(() => {
      expect(logged).toEqual([{ trackId: 11, valueMilli: 1000, personId: 3 }]);
    });
  });

  it('sends one entry for a fast double tap', async () => {
    serve('parent');
    stubApi({
      ...goalsStubs(),
      'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
      'GET /people': () => personList(),
      'GET /goals': () =>
        goalList({
          goals: [
            goal({
              id: 1,
              seriesId: 1,
              unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
              tracks: [own],
            }),
          ],
        }),
      'POST /goals/{id}/entries': ({ body }) => {
        logged.push(body);
        return goalEntry({ id: 77 });
      },
    });
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    const button = await screen.findByRole('button', { name: 'Log' });
    // Two taps in one breath: nothing has answered between them.
    fireEvent.click(button);
    fireEvent.click(button);
    await screen.findByRole('button', { name: 'Undo' });
    expect(logged).toHaveLength(1);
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

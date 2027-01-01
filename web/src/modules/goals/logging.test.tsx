import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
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
  session,
} from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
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
    ...eachSeries(() => goalDetail(mine)),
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
    logged.length = 0;
    voided.length = 0;
  });

  it.each([
    ['a parent', 'parent' as const, 'Log'],
    ['a kid for their own number', 'kid' as const, 'Log'],
    ['a parent, on a button with its own words', 'parent' as const, 'Drank water'],
  ])('lets %s log with one tap, and undo it', async (_name, who, label) => {
    renderModule(goalsModule, {
      at: '/goals',
      who,
      api: api({
        unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
        tracks: mine,
        ...(label === 'Log' ? {} : { logLabel: label }),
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

  it("says the server's refusal to an undo in its words, under its own title", async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...api({
          unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
          tracks: mine,
        }),
        'DELETE /goal-entries/{id}': () => refuse(403, 'That entry is not yours to undo.'),
      },
    });
    await tap('Log');
    await user.click(await screen.findByRole('button', { name: 'Undo' }));
    expect(await screen.findByText('That entry is not yours to undo.')).toBeVisible();
    expect(screen.getByText('Not undone')).toBeVisible();
  });

  it('sends one entry for a fast double tap', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...api({
          unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
          tracks: mine,
        }),
        'POST /goals/{id}/entries': ({ body }: { body: unknown }) => {
          logged.push(body);
          return goalEntry({ id: 77 });
        },
      },
    });
    const [button] = await screen.findAllByRole('button', { name: 'Log' });
    if (!button) throw new Error('no Log button');
    // Two taps in one breath: nothing has answered between them.
    fireEvent.click(button);
    fireEvent.click(button);
    await screen.findByRole('button', { name: 'Undo' });
    expect(logged).toHaveLength(1);
  });

  describe('at the bare wall', () => {
    const sharedTrack = goalTrack({
      trackId: 11,
      can: goalTrackCan({ canLog: false, logPersonIds: [1, 3] }),
    });
    delete sharedTrack.personId;
    const shared = [sharedTrack];

    function wall(unit: Parameters<typeof goalUnit>[0]) {
      let personId: number | undefined;
      return {
        ...api({ unit: goalUnit(unit), tracks: shared }),
        'GET /session': () =>
          session({
            kind: 'device',
            canAdmin: false,
            ...(personId !== undefined && { personId, role: 'kid' as const }),
          }),
        'POST /session/face': ({ body }: { body: { personId: number } }) => {
          personId = body.personId;
          return session({ kind: 'device', canAdmin: false, personId, role: 'kid' });
        },
      };
    }

    it.each([
      ['a count', { kind: 'count' as const, label: 'books', stepMilli: 1000 }, 1000],
      ['an amount', { kind: 'distance' as const, label: 'mi', stepMilli: 1000 }, 5000],
    ])('asks who it is, then logs %s for that person', async (_name, unit, valueMilli) => {
      renderModule(goalsModule, { at: '/goals', who: 'wall', api: wall(unit) });
      await tap('Log');
      const question = await screen.findByRole('dialog', { name: 'Who is it?' });
      await user.click(within(question).getByText('Fi'));
      if (valueMilli !== 1000) {
        const field = await screen.findByLabelText(/Amount, mi/);
        await user.clear(field);
        await user.type(field, '5');
        const dialog = await screen.findByRole('dialog');
        await user.click(within(dialog).getByRole('button', { name: 'Log' }));
      }
      await waitFor(() => {
        expect(logged).toEqual([{ trackId: 11, valueMilli, personId: 3 }]);
      });
    });

    it.each([
      {
        name: "a parent on a kid's one-owner number",
        track: goalTrack({
          trackId: 11,
          personId: 3,
          can: goalTrackCan({ canLog: false, logPersonIds: [3] }),
        }),
        sent: { trackId: 11, valueMilli: 1000 },
      },
      {
        name: 'a parent on a number only one kid may log',
        track: (() => {
          const track = goalTrack({
            trackId: 11,
            can: goalTrackCan({ canLog: false, logPersonIds: [3] }),
          });
          delete track.personId;
          return track;
        })(),
        sent: { trackId: 11, valueMilli: 1000, personId: 3 },
      },
    ])('logs for $name once the parent has given their PIN', async ({ track, sent }) => {
      let here = session({ kind: 'device', canAdmin: false });
      renderModule(goalsModule, {
        at: '/goals',
        who: 'wall',
        api: {
          ...api({
            tracks: [track],
            unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
          }),
          'GET /session': () => here,
          'POST /session/pin': () => {
            here = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
            return here;
          },
        },
      });
      await tap('Log');
      const question = await screen.findByRole('dialog', { name: 'Who is it?' });
      await user.click(within(question).getByText('Alex'));
      const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
      for (const digit of '1234') {
        await user.click(within(pad).getByRole('button', { name: digit }));
      }
      await user.click(within(pad).getByRole('button', { name: 'OK' }));
      await waitFor(() => {
        expect(logged).toEqual([sent]);
      });
    });
  });
});

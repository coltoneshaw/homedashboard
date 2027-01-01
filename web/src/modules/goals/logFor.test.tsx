import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderModule';
import {
  goal,
  goalDetail,
  goalEntry,
  goalList,
  goalTrack,
  goalTrackCan,
  goalUnit,
} from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import { goalsModule } from './module';

const user = userEvent.setup({ delay: null });
const logged: unknown[] = [];

/**
A number with an owner of its own, or (with none) a shared or household one.
*/
function trackFor(ownerId: number | undefined, logPersonIds: number[]) {
  const track = goalTrack({ trackId: 11, can: goalTrackCan({ logPersonIds }) });
  delete track.personId;
  return ownerId === undefined ? track : { ...track, personId: ownerId };
}

describe('who a log is for', () => {
  beforeEach(() => {
    logged.length = 0;
  });

  it.each([
    {
      name: "a parent logs on a kid's goal: the server credits its owner",
      who: 'parent' as const,
      audience: 'people' as const,
      track: trackFor(3, [3]),
      pick: undefined,
      sent: { trackId: 11, valueMilli: 1000 },
    },
    {
      name: 'a parent logs on a household goal: nobody is named and nobody is asked',
      who: 'parent' as const,
      audience: 'household' as const,
      track: trackFor(undefined, [1, 2, 3, 4]),
      pick: undefined,
      sent: { trackId: 11, valueMilli: 1000 },
    },
    {
      name: 'a parent logs on a shared number: asks who, sends that person',
      who: 'parent' as const,
      audience: 'people' as const,
      track: trackFor(undefined, [2, 3]),
      pick: 'Fi',
      sent: { trackId: 11, valueMilli: 1000, personId: 3 },
    },
    {
      name: 'a parent logs on a shared number only one may log: sends that person without asking',
      who: 'parent' as const,
      audience: 'people' as const,
      track: trackFor(undefined, [3]),
      pick: undefined,
      sent: { trackId: 11, valueMilli: 1000, personId: 3 },
    },
    {
      name: 'a kid logs their own number: nobody is named',
      who: 'kid' as const,
      audience: 'people' as const,
      track: trackFor(3, [3]),
      pick: undefined,
      sent: { trackId: 11, valueMilli: 1000 },
    },
    {
      name: 'a kid logs on a shared number: sends their own id and asks nobody',
      who: 'kid' as const,
      audience: 'people' as const,
      track: trackFor(undefined, [2, 3]),
      pick: undefined,
      sent: { trackId: 11, valueMilli: 1000, personId: 3 },
    },
    {
      name: 'a kid logs on a household goal: nobody is named and nobody is asked',
      who: 'kid' as const,
      audience: 'household' as const,
      track: trackFor(undefined, [1, 2, 3, 4]),
      pick: undefined,
      sent: { trackId: 11, valueMilli: 1000 },
    },
  ])('$name', async ({ who, audience, track, pick, sent }) => {
    const mine = goal({
      id: 1,
      seriesId: 1,
      title: 'Read twelve books',
      audience,
      unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
      tracks: [track],
    });
    renderModule(goalsModule, {
      at: '/goals?sheet=goals.goal&subject=1',
      who,
      api: {
        ...goalsStubs(),
        'GET /goals': () => goalList({ goals: [mine] }),
        ...eachSeries(() => goalDetail(mine)),
        'POST /goals/{id}/entries': ({ body }: { body: unknown }) => {
          logged.push(body);
          return goalEntry({ id: 77 });
        },
      },
    });
    const [log] = await screen.findAllByRole('button', { name: 'Log' });
    if (!log) throw new Error('no Log button');
    await user.click(log);
    if (pick !== undefined) {
      const question = await screen.findByRole('dialog', { name: 'Who is it?' });
      await user.click(within(question).getByText(pick));
    }
    await waitFor(() => {
      expect(logged).toEqual([sent]);
    });
    expect(screen.queryByRole('dialog', { name: 'Who is it?' })).not.toBeInTheDocument();
  });
});

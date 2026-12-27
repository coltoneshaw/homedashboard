import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { choreExtra, choreTripDay, choreTripWeek, choreWeekJob } from '@/test/wireFixtures';
import { choresModule } from '../module';

// The seed family is Alex 1, Jo 2, Fi 3, Wren 4; today is Monday 2026-12-14.
function show(week: () => ReturnType<typeof choreTripWeek>, extra: Stubs = {}) {
  const asked: (string | undefined)[] = [];
  renderModule(choresModule, {
    at: '/chores/travel',
    api: {
      ...choresStubs(),
      'GET /chores/trips/week': ({ query }) => {
        asked.push(query.get('from') ?? undefined);
        return week();
      },
      ...extra,
    },
  });
  return asked;
}

const monday = () =>
  choreTripWeek({
    days: [
      choreTripDay({
        day: '2026-12-14',
        away: [1],
        jobs: [
          choreWeekJob({ jobId: 1, title: 'Bins out', ownerId: 1, doerId: 2, isHandedOver: true }),
          choreWeekJob({
            jobId: 2,
            title: 'Vacuum',
            ownerId: 1,
            doerId: undefined,
            isExcused: true,
          }),
        ],
      }),
      ...choreTripWeek().days.slice(1),
    ],
    extra: [choreExtra({ personId: 2, jobs: 1, stars: 2 })],
  });

describe('the Travel week strip', () => {
  it('shows who is away, who does which job, what is excused and what stand-ins pick up', async () => {
    show(monday);
    const day = await screen.findByRole('group', { name: /^Monday/ });
    expect(within(day).getByText('Alex is away')).toBeVisible();
    expect(within(day).getByText('Bins out')).toBeVisible();
    expect(within(day).getByText('Jo for Alex')).toBeVisible();
    expect(within(day).getByText('Vacuum')).toBeVisible();
    expect(within(day).getByText('Excused for Alex')).toBeVisible();
    expect(within(day).queryByText(/as usual/)).toBeNull();
    // A day where nothing changed says only how many jobs go as usual.
    const quiet = screen.getByRole('group', { name: /^Tuesday/ });
    expect(within(quiet).getByText('1 job as usual')).toBeVisible();
    expect(within(quiet).queryByRole('list')).toBeNull();
    expect(screen.getByText('Jo picks up 1 job, 2 ★')).toBeVisible();
    expect(
      screen.getAllByRole('group', { name: /^(Mon|Tues|Wednes|Thurs|Fri|Satur|Sun)day/ }),
    ).toHaveLength(7);
  });

  it.each([
    {
      what: 'a plain job with no doer',
      job: { doerId: undefined, ownerId: undefined },
      text: ['1 job as usual'],
    },
    {
      what: 'a handed-over job to someone the family does not hold',
      job: { doerId: 99, ownerId: 1, isHandedOver: true },
      text: ['Take the bins', 'Not taken'],
    },
    {
      what: 'a handed-over job from someone the family does not hold',
      job: { doerId: 2, ownerId: 99, isHandedOver: true },
      text: ['Take the bins', 'Jo'],
    },
  ])('draws $what without a face and never says undefined', async ({ job, text }) => {
    show(() =>
      choreTripWeek({
        days: [
          choreTripDay({
            jobs: [choreWeekJob({ title: 'Take the bins', ...job })],
          }),
          ...choreTripWeek().days.slice(1),
        ],
      }),
    );
    const day = await screen.findByRole('group', { name: /^Monday/ });
    for (const line of text) expect(within(day).getByText(line)).toBeVisible();
    expect(day).not.toHaveTextContent('undefined');
  });

  it('steps by week and comes back to this week', async () => {
    const asked = show(() => choreTripWeek());
    await screen.findAllByRole('group', { name: /^Monday/ });
    await userEvent.click(screen.getByRole('button', { name: 'Later week' }));
    await screen.findByRole('button', { name: 'This week' });
    await userEvent.click(screen.getByRole('button', { name: 'Earlier week' }));
    await userEvent.click(screen.getByRole('button', { name: 'Earlier week' }));
    await userEvent.click(screen.getByRole('button', { name: 'This week' }));
    expect(new Set(asked)).toEqual(new Set(['2026-12-14', '2026-12-21', '2026-12-07']));
    expect(screen.queryByRole('button', { name: 'This week' })).toBeNull();
  });

  it('says so when the week cannot be loaded', async () => {
    show(() => choreTripWeek(), { 'GET /chores/trips/week': () => refuse(500, 'Week is down.') });
    expect(await screen.findByText('Could not load the week')).toBeVisible();
  });
});

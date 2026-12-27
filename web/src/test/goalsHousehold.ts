import type { Goal, GoalContainer, GoalEntry } from '@/lib/wire';
import type { Stubs } from './stubApi';
import {
  goal,
  goalContainer,
  goalContainerDetail,
  goalContainerList,
  goalContainerReference,
  goalDetail,
  goalEntry,
  goalEntryList,
  goalHealthCounts,
  goalList,
  goalRollup,
  goalTrack,
  goalTypeList,
  personList,
} from './wireFixtures';
import { eachSeries } from './goalSeries';

/**
One household's goals as the server sends them, built from `wireFixtures`:
a goal of each shape and each frame, one tracked by each person and one
shared, and containers whose roll-ups count what is in them.

- 1 "Read twelve books": a total over the year, tracked by each (two tracks).
- 2 "Walk three times a week": a level, repeating, shared.
- 3 "Book the ferry": steps, by a date, shared.
- 4 "Pick the holiday": a date, open, one owner.
*/
export function goalsHousehold() {
  const our = goalContainerReference();
  const home = goalContainerReference({ id: 2, name: 'Read more' });
  const fit = goalContainerReference({ id: 3, name: 'Keep moving' });

  const books: Goal = goal({
    id: 1,
    seriesId: 1,
    containerId: 2,
    containerPath: [our, home],
    title: 'Read twelve books',
    shape: 'total',
    frame: 'year',
    tracking: 'each',
    tracks: [
      goalTrack({ trackId: 11, personId: 1 }),
      goalTrack({
        trackId: 12,
        personId: 2,
        health: 'on_track',
        healthLabel: 'On track',
        tone: 'good',
      }),
    ],
  });
  const walks: Goal = goal({
    id: 2,
    seriesId: 2,
    containerId: 3,
    containerPath: [our, fit],
    title: 'Walk three times a week',
    shortTitle: 'Walks',
    typeKey: 'habit',
    shape: 'level',
    frame: 'repeating',
    rhythm: 'week',
    tracking: 'shared',
    ownerIds: [1, 2],
    supportIds: [],
    tracks: [
      goalTrack({
        trackId: 21,
        personId: 1,
        health: 'on_track',
        healthLabel: 'On track',
        tone: 'good',
      }),
    ],
  });
  const ferry: Goal = goal({
    id: 3,
    seriesId: 3,
    containerId: 1,
    containerPath: [our],
    title: 'Book the ferry',
    shortTitle: 'Ferry',
    typeKey: 'steps',
    shape: 'steps',
    frame: 'by_date',
    isStepsOrdered: true,
    tracking: 'shared',
    ownerIds: [1, 2],
    supportIds: [],
    tracks: [goalTrack({ trackId: 31, personId: 1 })],
  });
  const holiday: Goal = goal({
    id: 4,
    seriesId: 4,
    containerId: 1,
    containerPath: [our],
    title: 'Pick the holiday',
    shortTitle: 'Holiday',
    typeKey: 'date',
    shape: 'date',
    frame: 'open',
    tracking: 'shared',
    ownerIds: [2],
    supportIds: [],
    tracks: [goalTrack({ trackId: 41, personId: 2 })],
  });
  const goals = [books, walks, ferry, holiday];

  const rollupOf = (inside: readonly Goal[]) =>
    goalRollup({
      counts: goalHealthCounts({
        onTrack: inside.filter((g) => g.tracks.every((t) => t.health === 'on_track')).length,
        behind: inside.filter((g) => g.tracks.some((t) => t.health === 'behind')).length,
        push: 0,
      }),
      goalsOpen: inside.length,
      goalsDone: 0,
      paused: 0,
      gone: 0,
      byGoal: {
        paused: 0,
        gone: 0,
        done: 0,
        over: 0,
        behind: 0,
        push: 0,
        onTrack: inside.length,
        none: 0,
      },
    });
  const top: GoalContainer = goalContainer({
    id: 1,
    depth: 1,
    name: 'Our year',
    sortOrder: 0,
    path: [our],
    rollup: rollupOf(goals),
  });
  delete top.parentId;
  const containers = [
    top,
    goalContainer({ id: 2, name: 'Read more', path: [our, home], rollup: rollupOf([books]) }),
    goalContainer({
      id: 3,
      name: 'Keep moving',
      sortOrder: 2,
      path: [our, fit],
      rollup: rollupOf([walks]),
    }),
  ];

  const entries: GoalEntry[] = [
    goalEntry({ id: 41, trackId: 11, personId: 1 }),
    goalEntry({ id: 42, trackId: 12, personId: 2, on: '2026-12-12', note: '' }),
    goalEntry({ id: 43, trackId: 21, personId: 1, on: '2026-12-11', note: '' }),
  ];
  const entriesOf = (goalId: number) => {
    const trackIds = goals.find((g) => g.id === goalId)?.tracks.map((t) => t.trackId) ?? [];
    return entries.filter((entry) => trackIds.includes(entry.trackId));
  };

  return { goals, containers, entries, entriesOf };
}

/**
The routes a household's goals answer, and its people, for `stubApi` or `renderModule`. A test spreads it and replaces what it needs to differ.
*/
export function goalsStubs(): Stubs {
  const { goals, containers, entries, entriesOf } = goalsHousehold();
  const byId = (id: string | undefined) =>
    goals.find((g) => String(g.id) === id) ?? goals[0] ?? goal();
  return {
    // The family the goals belong to: names come from the server, never a made-up family.
    'GET /people': () => personList(),
    'GET /goals': ({ query }) => {
      const containerId = query.get('containerId');
      const personId = query.get('personId');
      const inside = goals.filter(
        (g) =>
          (containerId === null || g.containerPath.some((c) => String(c.id) === containerId)) &&
          (personId === null || g.ownerIds.includes(Number(personId))),
      );
      return goalList({ goals: inside });
    },
    'GET /goals/{id}': ({ path }) => goalDetail(byId(path['id'])),
    ...eachSeries(({ path }) => goalDetail(byId(path['id']))),
    'GET /goals/{id}/entries': ({ path }) =>
      goalEntryList({ entries: entriesOf(byId(path['id']).id) }),
    'GET /goal-entries': ({ query }) => {
      const personId = query.get('personId');
      return goalEntryList({
        entries: entries.filter(
          (entry) => personId === null || entry.personId === Number(personId),
        ),
      });
    },
    'GET /goal-containers': () => goalContainerList({ containers }),
    'GET /goal-containers/{id}': ({ path }) => {
      const container = containers.find((c) => String(c.id) === path['id']) ?? containers[0];
      return goalContainerDetail({
        ...(container ?? goalContainer()),
        goals: goals.filter((g) => g.containerPath.some((c) => String(c.id) === path['id'])),
      });
    },
    'GET /goal-types': () => goalTypeList(),
  };
}

import type { ChoresBoard, ChorePerson } from '@/lib/wire';
import type { Stubs } from './stubApi';
import {
  choreDay,
  choreJob,
  choreJobs,
  choreTrip,
  choreTripJob,
  choreTrips,
  shopReward,
  rewardShop,
  choreFamily,
  choreItem,
  choresBoard,
  chorePerson,
  choreTickResult,
  choreTicks,
  choreTripWeek,
  choreWeek,
  choreWinner,
  redemption,
  redemptionList,
  redemptionResult,
  starBank,
  starEntry,
  starLedger,
  starRules,
} from './wireFixtures';

/**
One household's chores as the server sends them, built from `wireFixtures`,
on Monday 14 December 2026 with Wednesday's jobs half done.

The race: Alex (2) and Jo (3) are tied on 6 stars for first, Fi (4) is
hidden from it (no stars, no place). Last week's winner is Jo.

- 10 "Feed the cat": daily.
- 11 "Take out the bins": weekly, due on Tuesday (the due day is 2).
- 12 "Tidy the shed": weekly, no due day.
- 13 "Clean the car": monthly.
- 14 "Return the library books": a one-off up for grabs, late.
- 15 "Water the plants": Fi's job, handed to Alex while Fi is away.

The shop has three rewards on the wheel and one off it; a spin is the last
redemption. Fi's watering is handed to Alex on a trip.
*/
export function choresHousehold() {
  const feed = choreItem({
    id: 10,
    title: 'Feed the cat',
    weekDone: [true, false, false, false, false, false, false],
  });
  const bins = choreItem({
    id: 11,
    title: 'Take out the bins',
    stretchLabel: 'This week',
    stretchName: 'This week',
    isEveryDay: false,
    stars: 2,
    dayPart: 'evening',
    due: 'today',
  });
  const shed = choreItem({
    id: 12,
    title: 'Tidy the shed',
    stretchLabel: 'This week',
    stretchName: 'This week',
    isEveryDay: false,
    stars: 2,
    due: 'later',
  });
  const car = choreItem({
    id: 13,
    title: 'Clean the car',
    stretchLabel: 'This month, any day',
    stretchName: 'This month',
    isEveryDay: false,
    stars: 4,
    due: 'month',
  });
  const grab = choreItem({
    id: 14,
    title: 'Return the library books',
    isEveryDay: false,
    stars: 3,
    due: 'late',
    dueOn: '2026-12-12',
  });
  const handed = choreItem({ id: 15, title: 'Water the plants', stars: 1, handedFrom: 4 });

  const alex = chorePerson({
    personId: 2,
    starsThisWeek: 6,
    starsLastWeek: 5,
    place: 1,
    placeLastWeek: 2,
    weeks: [choreWeek({ stars: 5, place: 2, weekStart: '2026-12-07' })],
    doneSoFar: 3,
    dueSoFar: 4,
    leftThisWeek: 2,
    leftStars: 4,
    jobs: [feed, bins, handed],
  });
  const jo = chorePerson({
    personId: 3,
    starsThisWeek: 6,
    starsLastWeek: 9,
    place: 1,
    placeLastWeek: 1,
    doneSoFar: 3,
    dueSoFar: 3,
    jobs: [feed, shed, car],
  });
  const fi: ChorePerson = {
    personId: 4,
    doneSoFar: 1,
    dueSoFar: 2,
    leftThisWeek: 1,
    leftStars: 1,
    leftToday: 1,
    canTick: true,
    jobs: [feed],
  };

  const board: ChoresBoard = choresBoard({
    family: choreFamily({
      doneSoFar: 7,
      dueSoFar: 9,
      starsThisWeek: 12,
      starsLastWeek: 14,
      lastWeekWinner: choreWinner({ personId: 3, stars: 9 }),
    }),
    people: [alex, jo, fi],
    grabs: [grab],
    days: [
      choreDay({ date: '2026-12-14', done: [{ personId: 2, count: 2 }] }),
      choreDay({ date: '2026-12-15', done: [] }),
    ],
  });

  const spin = redemption({
    id: 2,
    kind: 'spin',
    rewardId: 3,
    title: 'Pick the dinner',
    cost: 20,
    personId: 3,
  });
  const rewards = [
    shopReward({ id: 1, title: 'Pick the film', cost: 10, sortOrder: 1 }),
    shopReward({ id: 2, title: 'Stay up late', cost: 8, isOnWheel: true, sortOrder: 2 }),
    shopReward({
      id: 3,
      title: 'Pick the dinner',
      cost: 6,
      isOnWheel: true,
      sortOrder: 3,
      lastGot: { at: '2026-12-13T10:00:00Z', personId: 3 },
    }),
    shopReward({
      id: 4,
      title: 'A new book',
      cost: 15,
      isOnWheel: true,
      sortOrder: 4,
      starsToGo: 3,
    }),
  ];
  const shop = rewardShop({ rewards, lastRedemption: spin });
  const jobs = choreJobs({
    jobs: [feed, bins, shed, car, grab, handed].map((item, index) =>
      choreJob({
        id: item.id,
        title: item.title,
        stars: item.stars,
        sortOrder: index + 1,
      }),
    ),
  });
  const trips = choreTrips({
    trips: [
      choreTrip({
        id: 1,
        personId: 4,
        firstDay: '2026-12-22',
        lastDay: '2026-12-26',
        jobs: [choreTripJob({ jobId: 15, standInId: 2 }), choreTripJob({ jobId: 10 })],
      }),
    ],
  });
  return { board, spin, shop, jobs, trips, items: { feed, bins, shed, car, grab, handed } };
}

/**
The routes the Chores hooks use, answered from `choresHousehold`.
*/
export function choresStubs(): Stubs {
  const { board, spin, items, shop, jobs, trips } = choresHousehold();
  return {
    'GET /chores': () => board,
    'GET /rewards': () => shop,
    'GET /chores/jobs': () => jobs,
    'GET /chores/trips': () => trips,
    'GET /chores/trips/week': () => choreTripWeek(),
    'GET /chores/ticks': () => choreTicks(),
    'PUT /chores/jobs/{id}/done': () => choreTickResult({ item: { ...items.feed, isDone: true } }),
    'DELETE /chores/jobs/{id}/done': () => choreTickResult({ starsAdded: -1, starBalance: 11 }),
    'GET /stars': () => starBank(),
    'GET /stars/rules': () => starRules(),
    'GET /stars/ledger': () =>
      starLedger({ entries: [starEntry(), starEntry({ id: 2, kind: 'spin', amount: -20 })] }),
    'GET /rewards/redemptions': () => redemptionList({ redemptions: [spin, redemption()] }),
    'POST /rewards/{id}/buy': () => redemptionResult(),
    'POST /rewards/spin': () => redemptionResult({ redemption: spin, starBalance: 0 }),
    'DELETE /rewards/redemptions/{id}': () => redemption({ isRefunded: true }),
  };
}

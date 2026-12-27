import type {
  FitnessDay,
  FitnessNext,
  FitnessPerson,
  FitnessStrength,
  FitnessWorkout,
} from '@/lib/wire';
import { personColours } from '@/shared/ds';

/**
A made-up week for the gallery, so it never waits and never shows the
family's own training: lifts Monday and Wednesday, runs Tuesday, Thursday
and Saturday, Wednesday today.
*/
const lift: FitnessWorkout = {
  id: 1,
  personId: 1,
  day: '2026-12-21',
  kind: 'lift',
  title: 'Workout A',
  liftCount: 2,
  tenthsLifted: 102_500,
  note: '',
  isFromStrava: false,
  countsTowardPlan: false,
};

const run: FitnessWorkout = {
  id: 2,
  personId: 1,
  day: '2026-12-22',
  kind: 'run',
  title: 'Run',
  hundredthMiles: 320,
  seconds: 1716,
  paceSeconds: 536,
  note: '',
  isFromStrava: false,
  countsTowardPlan: false,
};

function day(
  date: string,
  planned: string[],
  workouts: FitnessWorkout[],
  isToday = false,
): FitnessDay {
  return { day: date, isToday, planned, workouts };
}

export const previewPerson: FitnessPerson = {
  personId: 1,
  plan: [
    { weekday: 1, kind: 'lift' },
    { weekday: 2, kind: 'run' },
    { weekday: 3, kind: 'lift' },
    { weekday: 4, kind: 'run' },
    { weekday: 6, kind: 'run' },
  ],
  days: [
    day('2026-12-21', ['lift'], [lift]),
    day('2026-12-22', ['run'], [run]),
    day('2026-12-23', ['lift'], [], true),
    day('2026-12-24', ['run'], []),
    day('2026-12-25', [], []),
    day('2026-12-26', ['run'], []),
    day('2026-12-27', [], []),
  ],
  planned: 5,
  done: 2,
  isRestWeek: false,
  isOnPace: true,
  hundredthMiles: 320,
  lastWeek: { planned: 5, done: 5 },
};

export const previewPeople: readonly { person: FitnessPerson; name: string; color: string }[] = [
  { person: previewPerson, name: 'Alex', color: personColours[0].value },
  {
    person: { ...previewPerson, personId: 2, done: 1, isOnPace: false },
    name: 'Jo',
    color: personColours[1].value,
  },
];

/**
A made-up lift for the gallery: eight sessions climbing by its step to the last.
*/
function previewLift(
  lift: string,
  lastTenths: number,
  stepTenths: number,
  lastDay: string,
): FitnessStrength {
  const days = [
    '2026-11-27',
    '2026-11-30',
    '2026-12-04',
    '2026-12-07',
    '2026-12-11',
    '2026-12-14',
    '2026-12-18',
    lastDay,
  ];
  return {
    personId: 1,
    lift,
    bestTenths: lastTenths,
    lastTenths,
    lastDay,
    recent: days.map((day, index) => ({
      day,
      topTenths: lastTenths - (days.length - 1 - index) * stepTenths,
    })),
    nextTenths: lastTenths + stepTenths,
    stepTenths,
    unit: 'lb',
    equipment: 'other',
    platesPerSideHundredths: [],
  };
}

/**
The made-up lift a gallery card named for one lift draws: the sample of
that name, or a plain one by that name when there is none.
*/
export function previewLiftNamed(name: string): FitnessStrength {
  return (
    previewLifts.find((each) => each.lift === name) ??
    previewLift(name === '' ? 'Squat' : name, 450, 50, '2026-12-23')
  );
}

/**
Made-up lifts for the gallery's Lifts tile, latest first.
*/
export const previewLifts: readonly FitnessStrength[] = [
  // The squat is on a 45 lb bar: 250 lb is 45, 45, 10 and 2.5 a side.
  {
    ...previewLift('Squat', 2450, 50, '2026-12-23'),
    equipment: 'barbell',
    barTenth: 450,
    platesPerSideHundredths: [4500, 4500, 1000, 250],
  },
  previewLift('Deadlift', 3150, 100, '2026-12-23'),
  previewLift('Bench press', 1700, 50, '2026-12-21'),
  previewLift('Overhead press', 1100, 50, '2026-12-21'),
];

/**
A made-up next session for the gallery's Next tile: today's lift.
*/
export const previewNext: FitnessNext = {
  personId: 1,
  day: '2026-12-23',
  kind: 'lift',
  isPlanned: true,
  regularId: 1,
  name: 'Workout B',
  lifts: [
    {
      exercise: 'Squat',
      sets: 5,
      reps: 5,
      tenths: 2500,
      stepTenths: 50,
      lastTenths: 2450,
      lastDay: '2026-12-21',
      isAsPlanned: true,
      warmups: 0,
    },
    {
      exercise: 'Overhead press',
      sets: 5,
      reps: 5,
      tenths: 1100,
      stepTenths: 50,
      lastTenths: 1100,
      lastDay: '2026-12-18',
      isAsPlanned: false,
      warmups: 0,
    },
    {
      exercise: 'Deadlift',
      sets: 1,
      reps: 5,
      tenths: 3150,
      stepTenths: 100,
      lastTenths: 3050,
      lastDay: '2026-12-18',
      isAsPlanned: true,
      warmups: 0,
    },
  ],
};

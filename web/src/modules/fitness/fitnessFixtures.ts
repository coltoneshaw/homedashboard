import type {
  FitnessDay,
  FitnessPerson,
  FitnessStrength,
  FitnessWeek,
  FitnessWorkout,
  FitnessWorkoutDetail,
} from '@/lib/wire';

/**
Builders for the Fitness wire types, the seed family's week of Monday,
December 14, 2026, with Wednesday today. They move to `test/wireFixtures.ts` once
the pull requests open on that file have merged.
*/
export function fitnessWorkout(overrides: Partial<FitnessWorkout> = {}): FitnessWorkout {
  return {
    id: 1,
    personId: 1,
    day: '2026-12-15',
    kind: 'run',
    title: 'Run',
    hundredthMiles: 320,
    seconds: 1716,
    paceSeconds: 536,
    note: '',
    isFromStrava: false,
    countsTowardPlan: false,
    ...overrides,
  };
}

function fitnessDay(overrides: Partial<FitnessDay> = {}): FitnessDay {
  return { day: '2026-12-14', isToday: false, planned: [], workouts: [], ...overrides };
}

const WEEK = [
  '2026-12-14',
  '2026-12-15',
  '2026-12-16',
  '2026-12-17',
  '2026-12-18',
  '2026-12-19',
  '2026-12-20',
];

/**
Alex's week: lift Monday and Wednesday, run Tuesday, Thursday and Saturday;
Monday's lift and Tuesday's run done.
*/
export function fitnessPerson(overrides: Partial<FitnessPerson> = {}): FitnessPerson {
  const planned: Record<string, string[]> = {
    '2026-12-14': ['lift'],
    '2026-12-15': ['run'],
    '2026-12-16': ['lift'],
    '2026-12-17': ['run'],
    '2026-12-19': ['run'],
  };
  const done: Record<string, FitnessWorkout[]> = {
    '2026-12-14': [
      {
        id: 11,
        personId: 1,
        day: '2026-12-14',
        kind: 'lift',
        title: 'Workout A',
        liftCount: 2,
        tenthPoundsLifted: 102_500,
        note: '',
        isFromStrava: false,
        countsTowardPlan: false,
      },
    ],
    '2026-12-15': [fitnessWorkout({ id: 12, day: '2026-12-15' })],
  };
  return {
    personId: 1,
    plan: [
      { weekday: 1, kind: 'lift' },
      { weekday: 2, kind: 'run' },
      { weekday: 3, kind: 'lift' },
      { weekday: 4, kind: 'run' },
      { weekday: 6, kind: 'run' },
    ],
    days: WEEK.map((day) =>
      fitnessDay({
        day,
        isToday: day === '2026-12-16',
        planned: planned[day] ?? [],
        workouts: done[day] ?? [],
      }),
    ),
    planned: 5,
    done: 2,
    isRestWeek: false,
    isOnPace: true,
    hundredthMiles: 320,
    lastWeek: { planned: 5, done: 5 },
    ...overrides,
  };
}

export function fitnessWeek(overrides: Partial<FitnessWeek> = {}): FitnessWeek {
  return { weekOf: '2026-12-14', people: [fitnessPerson()], isKept: false, ...overrides };
}

export function fitnessWorkoutDetail(
  overrides: Partial<FitnessWorkoutDetail> = {},
): FitnessWorkoutDetail {
  return {
    workout: fitnessWorkout({ id: 12, day: '2026-12-15', note: 'Felt easy' }),
    splits: [540, 520, 560],
    lifts: [],
    ...overrides,
  };
}

export function fitnessStrength(overrides: Partial<FitnessStrength> = {}): FitnessStrength {
  return {
    personId: 1,
    lift: 'Squat',
    bestTenthPounds: 2450,
    lastTenthPounds: 2450,
    lastDay: '2026-12-16',
    recent: [{ day: '2026-12-16', topTenthPounds: 2450 }],
    nextTenthPounds: 2500,
    stepTenthPounds: 50,
    unit: 'lb',
    equipment: 'barbell',
    barTenth: 450,
    platesPerSideHundredths: [4500, 4500, 1000, 250],
    ...overrides,
  };
}

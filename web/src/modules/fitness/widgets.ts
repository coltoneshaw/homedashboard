import type { FitnessStrengthList, FitnessWeek } from '@/lib/wire';
import { defineSheet, defineWidget, noSettings, tileRead, useFamily } from '@/shared/board';
import {
  DonePreview,
  DoneTile,
  LogPreview,
  LogTile,
  PeoplePreview,
  PeopleTile,
  WeekPreview,
  WeekTile,
} from './FitnessTiles';
import type { PersonSettings } from './FitnessTiles';
import { LiftPreview, LiftTile } from './LiftTile';
import type { LiftSettings } from './LiftTile';
import { LiftsPreview, LiftsTile } from './LiftsTile';
import { NextPreview, NextTile } from './NextTile';
import { WORKOUT_SHEET } from './sheetIds';
import { useFitnessWeek, weekQuery } from './useFitnessWeek';
import { strengthQuery, useStrength } from './useStrength';
import { WorkoutSheet } from './WorkoutSheet';

export const DONE_TILE = 'fitness.done';
export const WEEK_TILE = 'fitness.week';
export const LOG_TILE = 'fitness.log';
export const PEOPLE_TILE = 'fitness.people';
export const LIFTS_TILE = 'fitness.lifts';
export const NEXT_TILE = 'fitness.next';
export const LIFT_TILE = 'fitness.lift';

/**
What GET /fitness/week answers when nobody keeps a plan.
*/
const emptyState = {
  'GET /fitness/week': (): FitnessWeek => ({ weekOf: '2026-12-21', people: [], isKept: false }),
};

const reads = () => [tileRead(weekQuery())];

function parsePerson(raw: unknown): PersonSettings {
  return {
    personId:
      typeof raw === 'object' &&
      raw !== null &&
      'personId' in raw &&
      typeof raw.personId === 'number'
        ? raw.personId
        : -1,
  };
}

/**
A tile for each parent the server sent this reader, named after them. A
parent the reader is not sent is no choice, so their tiles are left off.
*/
function choicesFor(widget: string, what: string) {
  return function usePersonChoices() {
    const week = useFitnessWeek();
    const { people: family } = useFamily();
    const sent = new Set((week.data?.people ?? []).map((person) => person.personId));
    return family
      .filter((who) => sent.has(who.id))
      .map((who) => ({
        id: `${widget}:${String(who.id)}`,
        label: `${who.name}'s ${what}`,
        settings: { personId: who.id },
      }));
  };
}

export const doneWidget = defineWidget({
  id: DONE_TILE,
  name: 'Done this week',
  sizes: ['1x1', '2x1'],
  parse: parsePerson,
  useChoices: choicesFor(DONE_TILE, 'score'),
  reads,
  Component: DoneTile,
  Preview: DonePreview,
  emptyState,
});

export const weekWidget = defineWidget({
  id: WEEK_TILE,
  name: 'Training week',
  sizes: ['3x1', '4x1', '2x1', '4x2'],
  parse: parsePerson,
  useChoices: choicesFor(WEEK_TILE, 'week'),
  reads,
  Component: WeekTile,
  Preview: WeekPreview,
  emptyState,
});

export const logWidget = defineWidget({
  id: LOG_TILE,
  name: 'Workouts this week',
  sizes: ['2x1', '2x2'],
  parse: parsePerson,
  useChoices: choicesFor(LOG_TILE, 'workouts'),
  reads,
  Component: LogTile,
  Preview: LogPreview,
  emptyState,
});

export const peopleWidget = defineWidget({
  id: PEOPLE_TILE,
  name: 'Workouts',
  sizes: ['2x1', '6x2'],
  parse: noSettings,
  reads,
  Component: PeopleTile,
  Preview: PeoplePreview,
  emptyState,
});

export const liftsWidget = defineWidget({
  id: LIFTS_TILE,
  name: 'Lifts',
  sizes: ['2x1', '2x2'],
  parse: parsePerson,
  useChoices: choicesFor(LIFTS_TILE, 'lifts'),
  reads: () => [tileRead(weekQuery()), tileRead(strengthQuery())],
  Component: LiftsTile,
  Preview: LiftsPreview,
  emptyState: {
    ...emptyState,
    'GET /fitness/strength': (): FitnessStrengthList => ({ lifts: [], isKept: false }),
  },
});

export const nextWidget = defineWidget({
  id: NEXT_TILE,
  name: 'Next session',
  sizes: ['2x2', '2x1'],
  parse: parsePerson,
  useChoices: choicesFor(NEXT_TILE, 'next session'),
  reads,
  Component: NextTile,
  Preview: NextPreview,
  emptyState,
});

function parseLift(raw: unknown): LiftSettings {
  const lift =
    typeof raw === 'object' && raw !== null && 'lift' in raw && typeof raw.lift === 'string'
      ? raw.lift
      : '';
  return { ...parsePerson(raw), lift };
}

/**
A tile for each lift of each parent the server sent this reader.
*/
function useLiftChoices() {
  const week = useFitnessWeek();
  const strength = useStrength();
  const { people: family } = useFamily();
  const sent = new Set((week.data?.people ?? []).map((person) => person.personId));
  return (strength.data?.lifts ?? [])
    .filter((lift) => sent.has(lift.personId))
    .flatMap((lift) => {
      const who = family.find((person) => person.id === lift.personId);
      return who
        ? {
            id: `${LIFT_TILE}:${String(who.id)}:${lift.lift}`,
            label: `${who.name}'s ${lift.lift.toLowerCase()}`,
            settings: { personId: who.id, lift: lift.lift },
          }
        : [];
    });
}

export const liftWidget = defineWidget({
  id: LIFT_TILE,
  name: 'One lift',
  sizes: ['2x1'],
  parse: parseLift,
  useChoices: useLiftChoices,
  reads: () => [tileRead(weekQuery()), tileRead(strengthQuery())],
  Component: LiftTile,
  Preview: LiftPreview,
  emptyState: {
    ...emptyState,
    'GET /fitness/strength': (): FitnessStrengthList => ({ lifts: [], isKept: false }),
  },
});

export const workoutSheet = defineSheet({ id: WORKOUT_SHEET, Component: WorkoutSheet });

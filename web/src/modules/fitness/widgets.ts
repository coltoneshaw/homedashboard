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
import { LiftsPreview, LiftsTile } from './LiftsTile';
import { WORKOUT_SHEET } from './sheetIds';
import { useFitnessWeek, weekQuery } from './useFitnessWeek';
import { strengthQuery } from './useStrength';
import { WorkoutSheet } from './WorkoutSheet';

export const DONE_TILE = 'fitness.done';
export const WEEK_TILE = 'fitness.week';
export const LOG_TILE = 'fitness.log';
export const PEOPLE_TILE = 'fitness.people';
export const LIFTS_TILE = 'fitness.lifts';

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
  sizes: ['2x1'],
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

export const workoutSheet = defineSheet({ id: WORKOUT_SHEET, Component: WorkoutSheet });

import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { OutputAnswer, OutputAsk } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  goalUnit,
  outputAnswer,
  outputAsk,
  outputFact,
  personList,
  session,
} from '@/test/wireFixtures';
import { levelsOf, monthOf } from './daySquareLevels';
import { DaySquaresPreview, DaySquaresTile } from './DaySquaresTile';

// The fixtures' clock stands at Monday 14 December 2026.
/*
A number as these tests know it: no status or months unless one names them.
*/
function plainAnswer(overrides: Partial<OutputAnswer>): OutputAnswer {
  const made = outputAnswer(overrides);
  delete made.status;
  delete made.months;
  return made;
}

const workouts = (days: { on: string; valueMilli: number }[]): OutputAnswer =>
  plainAnswer({
    key: 'fitness.workouts',
    standing: 'ok',
    name: 'Workouts',
    unit: goalUnit({ label: 'days' }),
    valueMilli: days.reduce((sum, day) => sum + day.valueMilli, 0),
    words: '',
    detail: '',
    days,
  });

const levelOf = (label: string, day: number) =>
  screen
    .getByRole('img', { name: label })
    .querySelector<HTMLElement>(`[data-day="${CSS.escape(String(day))}"]`)?.dataset['level'];

describe('levelsOf', () => {
  it.each([
    { name: 'nothing', days: [], want: { 1: 0, 14: 0 } },
    {
      name: 'quarters of the busiest day',
      days: [
        { on: '2026-12-01', value: 8 },
        { on: '2026-12-02', value: 1 },
        { on: '2026-12-03', value: 4 },
        { on: '2026-12-04', value: 0 },
      ],
      want: { 1: 4, 2: 1, 3: 2, 4: 0 },
    },
    {
      name: 'a day of another month left out',
      days: [
        { on: '2026-11-30', value: 9 },
        { on: '2026-12-01', value: 3 },
      ],
      want: { 1: 2, 31: 0 },
    },
  ])('reads $name', ({ days, want }) => {
    const levels = levelsOf(days, monthOf('2026-12-14').first, monthOf('2026-12-14').length);
    expect(levels).toHaveLength(31);
    for (const [day, level] of Object.entries(want)) expect(levels[Number(day) - 1]).toBe(level);
  });
});

describe('day squares', () => {
  it.each<{ size: TileSize; label: string }>([
    { size: '1x1', label: 'Workouts, each day this week' },
    { size: '2x2', label: 'Workouts, each day this week' },
  ])('the gallery draws a made-up week at $size', ({ size, label }) => {
    renderUi(<DaySquaresPreview size={size} />);
    expect(screen.getByText('Workouts')).toBeInTheDocument();
    expect(screen.getByLabelText(label)).toBeInTheDocument();
    expect(screen.queryByText('Pick a number')).toBeNull();
  });

  it.each<{
    size: TileSize;
    window: NonNullable<OutputAsk['window']>;
    label: string;
    shown: number[];
  }>([
    { size: '2x1', window: 'week', label: 'Workouts, each day this week', shown: [14] },
    { size: '2x1', window: 'month', label: 'Workouts, each day this week', shown: [14] },
    { size: '2x2', window: 'month', label: 'Workouts, each day this month', shown: [1, 14] },
    { size: '2x2', window: 'week', label: 'Workouts, each day this week', shown: [14] },
  ])('draws a $window at $size as $label', async ({ size, window, label, shown }) => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs/read': () => ({
        answers: [
          workouts([
            { on: '2026-12-01', valueMilli: 1000 },
            { on: '2026-12-14', valueMilli: 1000 },
          ]),
        ],
      }),
    });
    renderUi(
      <DaySquaresTile
        settings={{
          title: '',
          follow: outputAsk({ key: 'fitness.workouts', window, byDay: true }),
        }}
        size={size}
      />,
    );
    expect(await screen.findByText('2')).toBeInTheDocument();
    expect(screen.getByText('Workouts')).toBeInTheDocument();
    for (const day of shown) expect(levelOf(label, day)).toBe('4');
  });

  it.each<{ size: TileSize; shown: string[] }>([
    { size: '1x1', shown: [] },
    { size: '2x1', shown: ['Most on Mondays', 'More than last week'] },
    { size: '2x2', shown: ['Most on Mondays', 'More than last week', 'Top day: Mon 14'] },
  ])('says what the server says about the days at $size', async ({ size, shown }) => {
    const said = ['Most on Mondays', 'More than last week', 'Top day: Mon 14'];
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs/read': () => ({
        answers: [
          {
            ...workouts([{ on: '2026-12-14', valueMilli: 1000 }]),
            facts: [
              outputFact({ label: 'weekday', words: said[0] ?? '' }),
              outputFact({ label: 'week', words: said[1] ?? '' }),
              outputFact({ label: 'biggest', words: said[2] ?? '' }),
            ],
          },
        ],
      }),
    });
    renderUi(
      <DaySquaresTile
        settings={{
          title: '',
          follow: outputAsk({ key: 'fitness.workouts', window: 'month', byDay: true }),
        }}
        size={size}
      />,
    );
    expect(await screen.findByText('1')).toBeInTheDocument();
    expect(said.filter((words) => screen.queryByText(words))).toEqual(shown);
  });

  it('draws a week that starts in the month before by date', async () => {
    // Friday 1 January 2027: its week runs Monday 28 December to Sunday 3 January.
    stubApi({
      'GET /session': () => session({ serverTime: '2027-01-01T15:00:00Z' }),
      'GET /people': () => personList(),
      'GET /outputs/read': () => ({
        answers: [
          workouts([
            { on: '2026-12-28', valueMilli: 2000 },
            { on: '2026-12-29', valueMilli: 1000 },
            { on: '2027-01-01', valueMilli: 2000 },
          ]),
        ],
      }),
    });
    renderUi(
      <DaySquaresTile
        settings={{
          title: '',
          follow: outputAsk({ key: 'fitness.workouts', window: 'week', byDay: true }),
        }}
        size="2x1"
      />,
    );
    expect(await screen.findByText('5')).toBeInTheDocument();
    const label = 'Workouts, each day this week';
    const drawn = [
      ...(screen.getByRole('img', { name: label }).children as HTMLCollectionOf<HTMLElement>),
    ].map((cell) => [cell.dataset['day'], cell.dataset['level']]);
    expect(drawn).toEqual([
      ['28', '4'],
      ['29', '2'],
      ['30', '0'],
      ['31', '0'],
      ['1', '4'],
      ['2', undefined],
      ['3', undefined],
    ]);
  });

  it('asks for a number when it follows nothing', () => {
    stubApi({ 'GET /people': () => personList() });
    renderUi(<DaySquaresTile settings={{ title: 'Runs', follow: '' }} size="2x1" />);
    expect(screen.getByText('Runs')).toBeInTheDocument();
    expect(screen.getByText('Pick a number')).toBeInTheDocument();
  });
});

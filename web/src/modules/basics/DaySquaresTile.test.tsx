import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { OutputAnswer, OutputAsk } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { levelsOf } from './daySquareLevels';
import { DaySquaresTile } from './DaySquaresTile';

// The fixtures' clock stands at Monday 14 December 2026.
const workouts = (days: { on: string; valueMilli: number }[]): OutputAnswer => ({
  key: 'fitness.workouts',
  standing: 'ok',
  name: 'Workouts',
  unit: { kind: 'count', label: 'days', decimals: 0, stepMilli: 1000 },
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
    const levels = levelsOf(days, '2026-12-14');
    expect(levels).toHaveLength(31);
    for (const [day, level] of Object.entries(want)) expect(levels[Number(day) - 1]).toBe(level);
  });
});

describe('day squares', () => {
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
        settings={{ title: '', follow: { key: 'fitness.workouts', window, byDay: true } }}
        size={size}
      />,
    );
    expect(await screen.findByText('2')).toBeInTheDocument();
    expect(screen.getByText('Workouts')).toBeInTheDocument();
    for (const day of shown) expect(levelOf(label, day)).toBe('4');
  });

  it('asks for a number when it follows nothing', () => {
    stubApi({ 'GET /people': () => personList() });
    renderUi(<DaySquaresTile settings={{ title: 'Runs', follow: '' }} size="2x1" />);
    expect(screen.getByText('Runs')).toBeInTheDocument();
    expect(screen.getByText('Pick a number')).toBeInTheDocument();
  });
});

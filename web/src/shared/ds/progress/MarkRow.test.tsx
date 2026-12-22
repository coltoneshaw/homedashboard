import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MarkRow } from './MarkRow';

describe('MarkRow', () => {
  it('counts a done mark', () => {
    renderUi(
      <MarkRow
        label="Workouts this week"
        marks={[
          { label: 'M', state: 'done' },
          { label: 'T', state: 'missed' },
          { label: 'W', state: 'now' },
          { label: 'T', state: 'open' },
        ]}
      />,
    );
    expect(screen.getByRole('img', { name: 'Workouts this week: 1 of 4' })).toBeVisible();
  });

  it('counts a caught-up mark as done and tells a left-out mark apart', () => {
    renderUi(
      <MarkRow
        label="Workouts this week"
        marks={[
          { label: 'M', state: 'done' },
          { label: 'T', state: 'caughtUp' },
          { label: 'W', state: 'leftOut' },
          { label: 'T', state: 'missed' },
        ]}
      />,
    );
    expect(
      screen.getByRole('img', { name: 'Workouts this week: 2 of 4, 1 left out' }),
    ).toBeVisible();
  });

  it('names a skipped mark and counts it as neither done nor missed', () => {
    renderUi(
      <MarkRow
        label="Date nights"
        marks={[
          { label: 'J', state: 'done' },
          { label: 'F', state: 'skipped' },
          { label: 'M', state: 'skipped' },
        ]}
      />,
    );
    expect(screen.getByRole('img', { name: 'Date nights: 1 of 3, 2 Skipped' })).toBeVisible();
  });

  it('gives each state a look of its own', () => {
    renderUi(
      <MarkRow
        label="Looks"
        marks={[
          { label: 'a', state: 'done' },
          { label: 'b', state: 'caughtUp' },
          { label: 'c', state: 'skipped' },
          { label: 'd', state: 'leftOut' },
        ]}
      />,
    );
    const states = ['a', 'b', 'c', 'd'].map((letter) => screen.getByText(letter).dataset['state']);
    expect(new Set(states).size).toBe(4);
  });
});

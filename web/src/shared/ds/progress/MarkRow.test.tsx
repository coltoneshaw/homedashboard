/// <reference types="node" />
import { readFileSync } from 'node:fs';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MarkRow } from './MarkRow';

const months = ['J', 'F', 'M', 'A', 'M', 'J', 'J', 'A', 'S', 'O', 'N', 'D'].map((label) => ({
  label,
  state: 'open' as const,
}));

/*
jsdom does no layout, so the width a mark may shrink to is checked on the stylesheet.
*/
const markRule = (
  /\.mark\s*\{([^}]*)/.exec(readFileSync(`${import.meta.dirname}/MarkRow.module.css`, 'utf8')) ?? []
)[1];

describe('MarkRow', () => {
  it('draws one box for each of the twelve months', () => {
    renderUi(<MarkRow marks={months} label="Date nights this year" />);
    const row = screen.getByRole('img', { name: 'Date nights this year: 0 of 12' });
    expect(row.children).toHaveLength(12);
    expect(row).toHaveTextContent('JFMAMJJASOND');
  });

  it('lets a box shrink below its letter, so twelve fit across a 390 px phone', () => {
    // A flex item's min-width is its content unless set; that pushed O, N and D off the card.
    expect(markRule).toMatch(/(^|;|\s)min-width:\s*0\s*;/);

  });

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

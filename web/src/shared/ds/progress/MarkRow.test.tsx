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

  // A tile short of height makes the boxes smaller than the row's width does:
  // each box measures itself, and one too small for its letter draws none.
  it('sizes each letter by its own box and drops it from a box too small for it', () => {
    const sheet = readFileSync(`${import.meta.dirname}/MarkRow.module.css`, 'utf8');
    expect(markRule).toMatch(/container:\s*mark\s*\/\s*inline-size/);
    expect(sheet).toMatch(
      /@container mark \(width < [\d.]+em\)\s*\{\s*\.word\s*\{\s*display:\s*none/,
    );
  });

  it.each([
    { name: 'month letters', labels: ['J', 'F', 'M'], chars: '1' },
    { name: 'two-letter days', labels: ['Mo', 'Tu', 'We'], chars: '2' },
    { name: 'three-letter days', labels: ['Mon', 'Tue', 'Wed'], chars: '3' },
    { name: 'four-letter words', labels: ['Week', 'Wknd', 'Rest'], chars: '4' },
    { name: 'five-letter words', labels: ['Early', 'Later', 'Night'], chars: '5' },
    { name: 'six-letter words', labels: ['Week 1', 'Week 2', 'Week 3'], chars: '6' },
    { name: 'longer words', labels: ['Wednesday', 'Thursday', 'Friday'], chars: '9' },
    {
      name: 'words past sixteen letters',
      labels: ['Seventeen letters', 'Short', 'Shorter'],
      chars: '16',
    },
  ])('says how long its words are, for the box a word needs: $name', ({ labels, chars }) => {
    renderUi(
      <MarkRow marks={labels.map((label) => ({ label, state: 'open' as const }))} label="A week" />,
    );
    const row = screen.getByRole('img', { name: 'A week: 0 of 3' });
    expect(row.dataset['chars']).toBe(chars);
    expect(row.querySelectorAll('[data-part="word"]')).toHaveLength(3);
  });

  // Where each word's size reaches xs, by its letters: below it the box draws no word.
  it.each([
    ['', '0.9em'],
    [".root[data-chars='2'] ", '1.7em'],
    [".root[data-chars='3'] ", '2.45em'],
    [".root[data-chars='4'] ", '3.25em'],
    [".root[data-chars='5'] ", '4em'],
    [".root[data-chars='6'] ", '4.8em'],
    [".root[data-chars='7'] ", '5.55em'],
    [".root[data-chars='8'] ", '6.35em'],
    [".root[data-chars='9'] ", '7.1em'],
    [".root[data-chars='10'] ", '7.9em'],
    [".root[data-chars='11'] ", '8.7em'],
    [".root[data-chars='12'] ", '9.45em'],
    [".root[data-chars='13'] ", '10.25em'],
    [".root[data-chars='14'] ", '11em'],
    [".root[data-chars='15'] ", '11.8em'],
    [".root[data-chars='16'] ", '12.55em'],
  ])('drops a word %s below %s', (scope, width) => {
    const sheet = readFileSync(`${import.meta.dirname}/MarkRow.module.css`, 'utf8');
    expect(sheet).toContain(
      `@container mark (width < ${width}) {\n  ${scope}.word {\n    display: none;`,
    );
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
    const states = ['a', 'b', 'c', 'd'].map(
      (letter) => screen.getByText(letter).closest<HTMLElement>('[data-state]')?.dataset['state'],
    );
    expect(new Set(states).size).toBe(4);
  });
});

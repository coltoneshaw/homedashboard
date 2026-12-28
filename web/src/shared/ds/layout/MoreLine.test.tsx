/// <reference types="node" />
import { readFileSync } from 'node:fs';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MoreLine } from './MoreLine';

/*
jsdom does no layout, so the line's height and its touch area are read from the stylesheet.
*/
const sheet = readFileSync(`${import.meta.dirname}/MoreLine.module.css`, 'utf8');

describe('MoreLine', () => {
  it.each([
    { name: 'a list that says what it holds', noun: 'to-dos', label: 'Show all 6 to-dos' },
    { name: 'a list that keeps the line in its rows', noun: undefined, label: '+4 more' },
  ])('opens the rest: $name', ({ noun, label }) => {
    renderUi(<MoreLine count={4} total={6} onOpen={() => undefined} {...(noun ? { noun } : {})} />);
    expect(screen.getByRole('button', { name: label })).toBeInTheDocument();
  });

  // q256 and q1051: the line is a real touch target on the wall and a touch
  // screen, and only its lane on a laptop. Nothing hangs behind the tile.
  it.each([
    {
      where: 'on a touch screen',
      rule: /@media \(pointer: coarse\)\s*\{\s*\.button\s*\{\s*height:\s*var\(--wall-touch\);\s*min-height:\s*min-content;/,
    },
    {
      where: 'on the wall',
      rule: /:global\(:root\[data-wall\]\) \.button\s*\{\s*height:\s*var\(--wall-touch\);\s*min-height:\s*min-content;/,
    },
  ])('is touch size $where', ({ rule }) => {
    expect(sheet).toMatch(rule);
  });

  it('is compact on a laptop and draws nothing behind the tile', () => {
    const base = sheet.slice(0, sheet.indexOf('@media'));
    expect(base).not.toMatch(/height:|::after|z-index/);
    expect(base).toMatch(/&::before\s*\{[^}]*bottom:\s*0;/);
  });

  // The list's gap above the line is spacing-xs (FitList.module.css): the
  // touch area reaches no higher, so a tap on the last row's tick is the tick's.
  it('reaches up no further than the gap above it, never over the row', () => {
    const listGap = /\.list\s*\{[^}]*gap:\s*var\((--mantine-spacing-\w+)\)/.exec(
      readFileSync(`${import.meta.dirname}/../lists/FitList.module.css`, 'utf8'),
    )?.[1];
    expect(listGap).toBe('--mantine-spacing-xs');
    expect(sheet).toMatch(/&::before\s*\{[^}]*top:\s*calc\(0\.1em - var\(--mantine-spacing-xs\)\)/);
  });
});

describe('MoreLine with short words', () => {
  it.each([
    { all: 1, words: '1 event', button: 'Show all 1 event on Mon 14' },
    { all: 4, words: '4 events', button: 'Show all 4 events on Mon 14' },
  ])('says "$words" on the line and names the day on the button', ({ all, words, button }) => {
    renderUi(
      <MoreLine
        count={all}
        total={all}
        noun="events on Mon 14"
        singular="event on Mon 14"
        short={{ one: 'event', many: 'events' }}
        onOpen={() => undefined}
      />,
    );
    expect(screen.getByText(words)).toBeVisible();
    expect(screen.getByRole('button', { name: button })).toBeVisible();
  });
});

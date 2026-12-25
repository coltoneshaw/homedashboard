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

  // Today's person tiles at 1024x768 had 93 px for a list: a row and a line a
  // finger tall did not fit, so each showed only "6 to-dos" over empty space.
  it('takes only its lane in the layout and keeps a finger-tall touch area', () => {
    expect(sheet).not.toMatch(/min-height/);
    expect(sheet).toMatch(/&::after\s*\{[^}]*height:\s*min\(\s*var\(--wall-touch\),/);
  });

  // review-823 on #1032: the part that hangs below the line was positioned, so it
  // painted over a control drawn just under a list. It is now under the tile's
  // body: only the tile's padding is left for it, and a control below keeps its presses.
  it.each([
    { part: 'above the line ends at its foot', rule: /&::before\s*\{[^}]*bottom:\s*0;/ },
    { part: 'below the line is under the body', rule: /&::after\s*\{[^}]*z-index:\s*-1;/ },
    {
      part: 'below the line stops at the tile padding, so the tile never scrolls',
      rule: /&::after\s*\{[^}]*calc\(100% \+ var\(--mantine-spacing-xs\) \+ var\(--mantine-spacing-lg\) - 0\.2em\)/,
    },
    {
      part: 'below the line stays in the tile, a stacking context',
      rule: /\.surface\s*\{[^}]*container:\s*tile \/ inline-size/,
      css: readFileSync(`${import.meta.dirname}/Tile.module.css`, 'utf8'),
    },
  ])('the touch area $part', ({ rule, css = sheet }) => {
    expect(css).toMatch(rule);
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

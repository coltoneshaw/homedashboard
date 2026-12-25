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
  it('takes only its lane in the layout and keeps a finger-tall touch area over the space around it', () => {
    expect(sheet).not.toMatch(/min-height/);
    expect(sheet).toMatch(
      /&::before\s*\{[^}]*inset-block:\s*calc\(\(100% - var\(--wall-touch\)\) \/ 2\)/,
    );
  });
});

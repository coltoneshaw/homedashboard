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
});

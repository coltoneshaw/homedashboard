import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { GlanceLines, GlanceNumber, GlanceRing } from './Glance';

describe('Glance', () => {
  it('lists each line under its label', () => {
    renderUi(<GlanceLines label="This week" lines={['One', 'Two']} />);
    const list = screen.getByRole('list', { name: 'This week' });
    expect(
      within(list)
        .getAllByRole('listitem')
        .map((item) => item.textContent),
    ).toEqual(['One', 'Two']);
  });

  it.each([
    {
      what: 'a count with its unit',
      isWide: true,
      unit: 'sleeps',
      words: 'until the trip',
      seen: ['182', 'sleeps', 'until the trip'],
    },
    {
      what: 'a number and its words',
      isWide: false,
      unit: undefined,
      words: 'read this year',
      seen: ['182', 'read this year'],
    },
  ])('draws $what', ({ isWide, unit, words, seen }) => {
    renderUi(
      <GlanceNumber
        top="Books"
        value="182"
        {...(unit !== undefined && { unit })}
        words={words}
        isWide={isWide}
        foot={<p>Weeks</p>}
      />,
    );
    for (const text of [...seen, 'Books', 'Weeks'])
      expect(screen.getByText(text)).toBeInTheDocument();
  });

  it('draws the ring and where it stands', () => {
    renderUi(<GlanceRing value={60} label="Swimming" standing="6 of 10" isWide />);
    expect(screen.getByRole('img', { name: 'Swimming: 60 percent' })).toBeInTheDocument();
    expect(screen.getByText('6 of 10')).toBeInTheDocument();
  });
});

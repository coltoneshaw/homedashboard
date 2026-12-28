import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Title } from './Title';
import classes from './Title.module.css';

describe('Title', () => {
  it('is a heading at its order', () => {
    renderUi(<Title order={3}>People</Title>);
    expect(screen.getByRole('heading', { level: 3, name: 'People' })).toBeVisible();
  });

  it.each([1, 2, 3, 4] as const)(
    'a number drawn at order %i is a span with the same look and is not in the outline',
    (order) => {
      renderUi(
        <>
          <Title order={order} data-testid="head">
            5
          </Title>
          <Title order={order} isHeading={false} data-testid="figure">
            5
          </Title>
        </>,
      );
      const head = screen.getByTestId('head');
      const figure = screen.getByTestId('figure');
      expect(screen.queryAllByRole('heading')).toEqual([head]);
      expect(figure.tagName).toBe('SPAN');
      expect(figure.className).toBe(head.className);
      expect(figure.getAttribute('style')).toBe(head.getAttribute('style'));
      expect(figure.dataset['order']).toBe(head.dataset['order']);
    },
  );

  // A clamp hides what passes the last line, and h1's line is as tall as its letters, so a clamped
  // heading takes a taller line: the tails of g, p and y are whole (the Up for grabs sheet's title).
  it.each([
    { clamp: 2, isTaller: true },
    { clamp: undefined, isTaller: false },
  ])('a heading clamped to $clamp lines takes a taller line: $isTaller', ({ clamp, isTaller }) => {
    renderUi(
      <Title order={1} {...(clamp === undefined ? {} : { lineClamp: clamp })}>
        Up for grabs
      </Title>,
    );
    const head = screen.getByRole('heading', { level: 1, name: 'Up for grabs' });
    expect(head.classList.contains(String(classes['clamped']))).toBe(isTaller);
  });
});

import type { CSSProperties } from 'react';

/**
A person's colour as CSS: a theme colour's name becomes its variable, and
anything else (a stored hex) is used as it is.
*/
export function paint(color: string): string {
  return /^[a-z]+$/i.test(color) ? `var(--mantine-color-${color}-filled)` : color;
}

/**
The two colours of an event on two calendars, for a class that paints them
side by side (the first on the left, the second on the right). The class
reads `--half-from` and `--half-to`.
*/
export function halves(colors: readonly string[]): CSSProperties | undefined {
  const [from, to] = colors;
  return from === undefined || to === undefined
    ? undefined
    : ({ '--half-from': paint(from), '--half-to': paint(to) } as CSSProperties);
}

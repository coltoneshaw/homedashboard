/*
The colors a chart or a bar is drawn in, named by what they say. A screen
asks for the meaning and the design system answers; it never names a color.
*/

const attention = 'var(--mantine-color-coral-6)';
const active = 'var(--wall-active, var(--mantine-primary-color-filled))';

/**
How full a limit is, as the fill of its bar: plain until it is close, then
the attention color, and at its strongest when it is over.
*/
export function limitFill(percent: number): string {
  if (percent >= 100) return attention;
  if (percent >= 85) return `color-mix(in srgb, ${attention} 60%, transparent)`;
  return active;
}

/**
The mark on a bar where the limit is.
*/
export const limitMark = attention;

/**
The lines of a chart, by what each one is.
*/
export const seriesColour = {
  spent: active,
  pace: 'var(--mantine-color-dimmed)',
  saved: 'var(--mantine-color-green-6)',
} as const;

/**
Money in and money out, drawn side by side: green in and coral out on every
theme, the pair the family picked. In is not the theme's active color, which
is blue on Everyday. Both are a shade deeper than the dot colors so each box
stands 3:1 off a light and a dark tile.
*/
export const flowColour = {
  in: 'var(--mantine-color-green-8)',
  out: 'var(--mantine-color-coral-7)',
} as const;

const HEAT = [
  'color-mix(in srgb, var(--mantine-color-text) 14%, transparent)',
  `color-mix(in srgb, ${active} 25%, transparent)`,
  `color-mix(in srgb, ${active} 50%, transparent)`,
  `color-mix(in srgb, ${active} 75%, transparent)`,
  active,
] as const;

/**
How much was spent on a day, as a cell of a calendar: 0 is nothing, 4 the most.
*/
export function heatColour(level: number): string {
  return HEAT[level] ?? HEAT[0];
}

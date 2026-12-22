/*
The colours a chart or a bar is drawn in, named by what they say. A screen
asks for the meaning and the design system answers; it never names a colour.
*/

const attention = 'var(--mantine-color-coral-6)';
const active = 'var(--wall-active, var(--mantine-primary-color-filled))';

/**
How full a limit is, as the fill of its bar: plain until it is close, then
the attention colour, and at its strongest when it is over.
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

const SLICES = [
  'var(--mantine-color-blue-5)',
  'var(--mantine-color-cyan-5)',
  'var(--mantine-color-teal-5)',
  'var(--mantine-color-grape-5)',
  'var(--mantine-color-lime-6)',
  'var(--mantine-color-gray-5)',
] as const;

/**
One category among several in a chart, by its place in the list. They repeat
after six.
*/
export function sliceColour(index: number): string {
  return SLICES[index % SLICES.length] ?? SLICES[0];
}

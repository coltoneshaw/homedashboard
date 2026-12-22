export const INK = 'var(--mantine-color-text)';
export const WARN = 'var(--mantine-color-orange-6)';
export const OVER = 'var(--mantine-color-red-6)';
const FLOW = 'var(--mantine-color-blue-6)';
export const FAINT = 'color-mix(in srgb, var(--mantine-color-text) 14%, transparent)';
export const TICK = { fontSize: 'var(--mantine-font-size-sm)', fill: 'currentColor' };

export function barColor(percent: number): string {
  if (percent >= 100) return OVER;
  if (percent >= 85) return WARN;
  return FLOW;
}

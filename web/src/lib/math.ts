/**
A number held between a low and a high end: clamp(130, 0, 100) is 100.
*/
export function clamp(value: number, low: number, high: number): number {
  return Math.max(low, Math.min(value, high));
}

/**
A share held between 0 and 100, for a bar or a ring.
*/
export function clampPercent(value: number): number {
  return clamp(value, 0, 100);
}

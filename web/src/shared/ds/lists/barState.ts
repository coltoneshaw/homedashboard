/**
How a bar is coloured: `over` at 100 or more, `close` from `closeAt`, else
`normal`.
*/
export function barState(percent: number, closeAt = 85): 'over' | 'close' | 'normal' {
  if (percent >= 100) return 'over';
  if (percent >= closeAt) return 'close';
  return 'normal';
}

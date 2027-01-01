/**
The words on a goal's Log button: its own, or Log. The one place they are
read, wherever the button is drawn.
*/
export function logWords(goal: { logLabel?: string }, otherwise = 'Log'): string {
  return goal.logLabel ?? otherwise;
}

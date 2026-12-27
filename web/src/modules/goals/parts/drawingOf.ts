import type { Goal, GoalTrack } from '@/lib/wire';

/**
The drawings a goal offers, the usual one first: what the server sent.
*/
function drawingsOf(goal: Goal): readonly string[] {
  return goal.drawings.length > 0 ? goal.drawings : ['bar'];
}

/**
The drawing a goal is shown as: `display` when the goal offers it, else its usual one.
*/
export function chosenDrawing(goal: Goal, display?: string): string {
  const allowed = drawingsOf(goal);
  return display && allowed.includes(display) ? display : (allowed[0] ?? 'bar');
}

/**
Whether a goal has nothing to draw: a strip or a ladder the server sent no
cells for, as it does for a goal nobody can tick.
*/
export function isBlank(goal: Goal, track: GoalTrack, display?: string): boolean {
  return (
    ['days', 'periods', 'ladder'].includes(chosenDrawing(goal, display)) && track.cells.length === 0
  );
}

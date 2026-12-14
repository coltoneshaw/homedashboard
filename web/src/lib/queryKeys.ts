/**
Every query key in one place, so "what does this mutation invalidate" is
answered by reading one file rather than by grepping string literals.
*/
export const qk = {
  health: () => ['health'] as const,
  notes: () => ['notes'] as const,
};

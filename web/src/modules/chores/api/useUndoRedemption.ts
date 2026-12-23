import { useChange } from '@/lib/useChange';

/**
Takes back a reward just bought: the stars go back in the bank. The server
says who may and until when, and says no in words: "A spin cannot be taken
back. Ask a parent."
*/
export function useUndoRedemption() {
  return useChange('DELETE /rewards/redemptions/{id}', (id: number) => ({ path: { id } }));
}

import { useChange } from '@/lib/useChange';
import type { VoiceSaid } from '@/lib/wire';

/**
Asks the server what a typed sentence means. Nothing is added by it, and a locked wall may ask, so it never opens a PIN pad.
*/
export function useHear() {
  return useChange('POST /voice/hear', (text: string) => ({ body: { text } }), { willAsk: false });
}

/**
Adds the items a person kept. A locked wall asks for a parent's PIN, as for any change.
*/
export function useConfirm() {
  return useChange('POST /voice/confirm', (items: VoiceSaid[]) => ({ body: { items } }));
}

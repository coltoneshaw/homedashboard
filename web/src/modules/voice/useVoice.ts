import { useChange } from '@/lib/useChange';
import type { VoiceSaid } from '@/lib/wire';

/**
Asks the server what a typed sentence means. Nothing is added by it, and a locked wall may ask, so it never opens a PIN pad.
*/
export function useHear() {
  return useChange('POST /voice/hear', (text: string) => ({ body: { text } }), {
    willAsk: false,
    // The words of a spoken sentence are sent as text, never held for a network that comes back later.
    networkMode: 'always',
    // The sentence and what was made of it are a person's words: the write is forgotten as it ends.
    gcTime: 0,
  });
}

/**
Adds the items a person kept. A locked wall asks for a parent's PIN, as for any change.
*/
export function useConfirm() {
  return useChange('POST /voice/confirm', (items: VoiceSaid[]) => ({ body: { items } }), {
    // The items are a person's words: nothing is left in the cache once the sheet is closed.
    gcTime: 0,
  });
}

import { useChange } from '@/lib/useChange';

/**
Tells the server a person has looked at their log up to a moment, which
takes the blue dots away from the next viewing.
*/
export function useLogSeen() {
  // Nobody asked for this write: on a locked screen it fails quietly, with no PIN pad.
  return useChange(
    'PUT /log/seen',
    (given: { personId: number; upTo: string }) => ({ body: given }),
    { willAsk: false },
  );
}

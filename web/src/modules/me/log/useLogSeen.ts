import { useChange } from '@/lib/useChange';

/**
Tells the server a person has looked at their log up to a moment, which
takes the blue dots away from the next viewing.
*/
export function useLogSeen() {
  return useChange('PUT /log/seen', (given: { personId: number; upTo: string }) => ({
    body: given,
  }));
}

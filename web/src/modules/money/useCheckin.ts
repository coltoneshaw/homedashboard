import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { useChange } from '@/lib/useChange';
import type { CheckinStep } from './checkinNames';
import { moneyKeys } from './useBudget';

/**
The monthly check-in as the server sends it: the month under review, the four steps, the notes written so far and last month's notes.
*/
export function useCheckin() {
  return useQuery({
    queryKey: moneyKeys.sub('checkin'),
    queryFn: () => api('GET /money/checkin'),
  });
}

/**
Writes a step's note (an empty one clears it) and finishes the month.
*/
export function useCheckinChanges(month: string) {
  const saveNote = useChange(
    'PUT /money/checkin/{month}/notes/{step}',
    (given: { step: CheckinStep; body: string }) => ({
      path: { month, step: given.step },
      body: { body: given.body },
    }),
  );
  const finish = useChange('POST /money/checkin/{month}/finish', () => ({ path: { month } }));
  return { saveNote, finish };
}

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiVoid } from '@/lib/api';
import type { EnrollDevice } from '@/lib/wire';

/**
Enrols this browser as a device with the token from an enrol link. The server
answers with the device cookie and nothing else, so the session and everything
after it is asked for again; the mutation is not done until that has happened,
and whoever navigates next lands on a screen that already knows it is enrolled.
*/
export function useEnroll() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: EnrollDevice) => apiVoid('POST', '/session/device', input),
    onSuccess: () => client.invalidateQueries(),
  });
}

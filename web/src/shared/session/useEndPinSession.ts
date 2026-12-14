import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiVoid } from '@/lib/api';

/**
Locks the device again. Every query is asked for again afterwards, whether or
not the server still knew the session, so parents-only content leaves the
screen at once.
*/
export function useEndPinSession() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => apiVoid('DELETE', '/session/pin'),
    onSettled: () => {
      void client.invalidateQueries();
    },
  });
}

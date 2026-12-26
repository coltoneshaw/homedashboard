import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PlusAction } from '@/lib/wire';

/**
The household's order for the dock's Add list and what it leaves out.
Anyone may read it, a bare wall too.
*/
export function usePlusList() {
  return useQuery({
    queryKey: qk.plus.all(),
    queryFn: () => api('GET /plus'),
  });
}

/**
Saves the whole list: a parent's write, so a locked wall asks for a PIN.
*/
export function useSavePlusList() {
  return useChange('PUT /plus', (actions: readonly PlusAction[]) => ({
    body: { actions: [...actions] },
  }));
}

import { useQueryClient } from '@tanstack/react-query';
import type { QueryKey } from '@tanstack/react-query';

/**
Asks for reads again, calling off any that never answered first: a read asked for
again while it runs is handed the same stuck request.
*/
export function useAskAgain() {
  const client = useQueryClient();
  return (keys: readonly QueryKey[]) => {
    for (const queryKey of keys) {
      void client.cancelQueries({ queryKey }).then(() => client.refetchQueries({ queryKey }));
    }
  };
}

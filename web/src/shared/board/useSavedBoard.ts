import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';
import { useChange } from '@/lib/useChange';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Board, BoardInput } from '@/lib/wire';

/**
How the family arranged a board, as the server keeps it for every screen.
With `isWanted` false nothing is asked: a board that starts from no
template reads none.
*/
export function useSavedBoard(key: string, { isWanted = true }: { isWanted?: boolean } = {}) {
  return useQuery({
    ...savedBoardQuery(key),
    enabled: isWanted,
    // A screen with no server behind it (a draft, a test) shows its own layout at once.
    retry: false,
  });
}

/**
How one board is arranged, as the server keeps it: the read `useSavedBoard`
runs and the warm pass (`warm.ts`) runs before the board is opened.
*/
export function savedBoardQuery(key: string) {
  return queryOptions({
    queryKey: qk.dashboard.detail(key),
    queryFn: () => api('GET /boards/{key}', { path: { key } }),
  });
}

/**
Saves a board's whole arrangement. What the server answers becomes what every reader of the board sees.
*/
export function useSaveBoard(key: string) {
  const client = useQueryClient();
  return useChange('PUT /boards/{key}', (input: BoardInput) => ({ path: { key }, body: input }), {
    after: (saved) => {
      client.setQueryData(qk.dashboard.detail(key), saved);
    },
  });
}

/**
Saves an arrangement under another board's key: this board's layout made
the starting layout of every board that starts from that one.
*/
export function useSaveBoardAs() {
  const client = useQueryClient();
  return useChange(
    'PUT /boards/{key}',
    ({ key, input }: { key: string; input: BoardInput }) => ({ path: { key }, body: input }),
    {
      after: (saved, { key }) => {
        client.setQueryData(qk.dashboard.detail(key), saved);
      },
    },
  );
}

/**
Forgets how a board was arranged, so it shows its starting layout again.
*/
export function useResetBoard(key: string) {
  const client = useQueryClient();
  return useChange('DELETE /boards/{key}', () => ({ path: { key } }), {
    after: () => {
      client.setQueryData(qk.dashboard.detail(key), (held: Board | undefined) =>
        held
          ? {
              key: held.key,
              canArrange: held.canArrange,
              isLocked: held.isLocked,
              isArranged: false,
              items: [],
            }
          : held,
      );
    },
  });
}

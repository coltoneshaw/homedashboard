import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Board, BoardInput } from '@/lib/wire';

const pathOf = (key: string) => `/boards/${encodeURIComponent(key)}`;

/**
How the family arranged a board, as the server keeps it for every screen.
*/
export function useSavedBoard(key: string) {
  return useQuery({
    queryKey: qk.dashboard.detail(key),
    queryFn: () => apiJson<Board>('GET', pathOf(key)),
    // A screen with no server behind it (a draft, a test) shows its own layout at once.
    retry: false,
    staleTime: 30_000,
  });
}

/**
Saves a board's whole arrangement. What the server answers becomes what every reader of the board sees.
*/
export function useSaveBoard(key: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: BoardInput) => apiJson<Board>('PUT', pathOf(key), input),
    onSuccess: (saved) => {
      client.setQueryData(qk.dashboard.detail(key), saved);
    },
  });
}

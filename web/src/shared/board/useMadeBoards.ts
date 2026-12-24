import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { MadeBoard } from '@/lib/wire';

/**
The boards a parent made that whoever is at this screen may see, in the
order they were made. The server cuts the list: a board this reader may not
see is not in it.
*/
export function useMadeBoards() {
  return useQuery({
    queryKey: qk.dashboard.sub('made-boards'),
    queryFn: async ({ signal }): Promise<readonly MadeBoard[]> => {
      const { boards } = await api('GET /made-boards', { signal });
      return boards;
    },
    retry: false,
  });
}

/**
Makes a board: the name, and whether the whole family sees it (a parent
alone otherwise). Answers with the board, so the screen can open it.
*/
export function useMakeBoard() {
  return useChange('POST /made-boards', (given: { name: string; everyone: boolean }) => ({
    body: given,
  }));
}

/**
Renames a board. Its address does not change.
*/
export function useRenameBoard() {
  return useChange('PUT /made-boards/{key}', (given: { key: string; name: string }) => ({
    path: { key: given.key },
    body: { name: given.name },
  }));
}

/**
Removes a board, its tiles and who sees it. There is no undo.
*/
export function useRemoveBoard() {
  return useChange('DELETE /made-boards/{key}', (key: string) => ({ path: { key } }));
}

import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { AddListItem } from '@/lib/wire';

/**
The read of every list this reader may see: what the settings panel offers and
what the tiles name.
*/
function listsQuery() {
  return queryOptions({
    queryKey: qk.lists.list(),
    queryFn: async ({ signal }) => {
      const { lists } = await api('GET /lists', { signal });
      return lists;
    },
  });
}

/**
Every list this reader may see, in the server's order.
*/
export function useLists() {
  return useQuery(listsQuery());
}

/**
The read of one list and its rows.
*/
export function listQuery(id: number) {
  return queryOptions({
    queryKey: qk.lists.detail(id),
    queryFn: () => api('GET /lists/{id}', { path: { id } }),
  });
}

/**
One list and its rows: open first, then ticked, as the server sends them.
*/
export function useList(id: number) {
  return useQuery(listQuery(id));
}

/**
Puts a row on a list. On a list with amounts the server joins it to the same thing already there.
*/
export function useAddItem(id: number) {
  return useChange('POST /lists/{id}/items', (body: AddListItem) => ({ path: { id }, body }));
}

/**
Ticks a row.
*/
export function useTickItem(id: number) {
  return useChange('PUT /lists/{id}/items/{itemId}/done', (itemId: number) => ({
    path: { id, itemId },
  }));
}

/**
Puts a ticked row back.
*/
export function useUntickItem(id: number) {
  return useChange('DELETE /lists/{id}/items/{itemId}/done', (itemId: number) => ({
    path: { id, itemId },
  }));
}

/**
Takes a row off. The server says who may, on each row.
*/
export function useRemoveItem(id: number) {
  return useChange('DELETE /lists/{id}/items/{itemId}', (itemId: number) => ({
    path: { id, itemId },
  }));
}

/**
Takes every ticked row off. A parent only.
*/
export function useClearItems(id: number) {
  return useChange('DELETE /lists/{id}/done', () => ({ path: { id } }));
}

import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { AddListItem, AddMealRecipeToList } from '@/lib/wire';

/**
The kind of the one list Meals keeps.
*/
const groceriesKind = 'meals.groceries';

/**
The grocery list: the open items in the order they were added, then the ticked
ones, or null when the reader may not see it. Every Meals screen reads this one
answer.
*/
export function useGroceries() {
  return useQuery({ ...groceriesQuery(), select: (list) => list?.items ?? null });
}

/**
The read of the grocery list: what `useGroceries` runs and what a board
fetches before it is opened. It is the platform list of the Meals kind, found
in the reader's lists; a list a parent hid from them is not there.
*/
export function groceriesQuery() {
  return queryOptions({
    queryKey: qk.lists.sub(groceriesKind),
    queryFn: async () => {
      const { lists } = await api('GET /lists');
      const found = lists.find((list) => list.kind === groceriesKind);
      return found ? api('GET /lists/{id}', { path: { id: found.id } }) : null;
    },
  });
}

/**
The grocery list's id, once it is read.
*/
function useListId() {
  return useQuery({ ...groceriesQuery(), select: (list) => list?.id ?? 0 }).data ?? 0;
}

/**
Puts something on the list. The server joins it to the same thing already there.
*/
export function useAddGrocery() {
  const id = useListId();
  return useChange('POST /lists/{id}/items', (body: AddListItem) => ({ path: { id }, body }));
}

/**
Ticks an item: it is in the trolley.
*/
export function useTickGrocery() {
  const id = useListId();
  return useChange('PUT /lists/{id}/items/{itemId}/done', (itemId: number) => ({
    path: { id, itemId },
  }));
}

/**
Puts a ticked item back on the list.
*/
export function useUntickGrocery() {
  const id = useListId();
  return useChange('DELETE /lists/{id}/items/{itemId}/done', (itemId: number) => ({
    path: { id, itemId },
  }));
}

/**
Takes an item off the list. The server says who may.
*/
export function useRemoveGrocery() {
  const id = useListId();
  return useChange('DELETE /lists/{id}/items/{itemId}', (itemId: number) => ({
    path: { id, itemId },
  }));
}

/**
Takes every ticked item off the list. Parents only.
*/
export function useClearGroceries() {
  const id = useListId();
  return useChange('DELETE /lists/{id}/done', () => ({ path: { id } }));
}

/**
Puts a recipe's ingredients on the list. The server scales, joins and counts; it
answers with each item it made or grew.
*/
export function useAddFromRecipe() {
  return useChange('POST /meals/groceries/from-recipe', (body: AddMealRecipeToList) => ({ body }));
}

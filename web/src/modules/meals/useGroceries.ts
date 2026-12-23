import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { AddMealGrocery } from '@/lib/wire';

const keys = keysFor('meals');

/**
The grocery list: the open items in the order they were added, then the ticked
ones. Every Meals screen reads this one answer.
*/
export function useGroceries() {
  return useQuery({
    queryKey: keys.sub('groceries'),
    queryFn: () => api('GET /meals/groceries'),
    select: (list) => list.items,
  });
}

/**
Puts something on the list. The server joins it to the same thing already there.
*/
export function useAddGrocery() {
  return useChange('POST /meals/groceries', (body: AddMealGrocery) => ({ body }));
}

/**
Ticks an item: it is in the trolley.
*/
export function useTickGrocery() {
  return useChange('PUT /meals/groceries/{id}/done', (id: number) => ({ path: { id } }));
}

/**
Puts a ticked item back on the list.
*/
export function useUntickGrocery() {
  return useChange('DELETE /meals/groceries/{id}/done', (id: number) => ({ path: { id } }));
}

/**
Takes an item off the list. The server says who may.
*/
export function useRemoveGrocery() {
  return useChange('DELETE /meals/groceries/{id}', (id: number) => ({ path: { id } }));
}

/**
Takes every ticked item off the list. Parents only.
*/
export function useClearGroceries() {
  return useChange('DELETE /meals/groceries/done');
}

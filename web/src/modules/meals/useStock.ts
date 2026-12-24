import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { AddMealStock } from '@/lib/wire';

const keys = keysFor('meals');

/**
Where something is kept, as the server names the places.
*/
export const places = ['Freezer', 'Fridge', 'Pantry'] as const;

/**
What is in the house, by name. Every stock screen reads this one answer.
*/
export function useStock() {
  return useQuery({ ...stockQuery(), select: (list) => list.items });
}

/**
The read of what is in the house: what `useStock` runs and what a board
fetches before it is opened.
*/
export function stockQuery() {
  return queryOptions({
    queryKey: keys.sub('stock'),
    queryFn: () => api('GET /meals/stock'),
  });
}

/**
Adds something. A name already there counts more instead.
*/
function useAddStock() {
  return useChange('POST /meals/stock', (body: AddMealStock) => ({ body }));
}

/**
Counts one thing up (above 0) or down (below 0). At none it leaves the list.
*/
function useCountStock() {
  return useChange('PUT /meals/stock/{id}/count', (given: { id: number; by: number }) => ({
    path: { id: given.id },
    body: { by: given.by },
  }));
}

/**
Add, use one and one more, for any screen that shows stock, with the latest
refusal in the server's words. Starting one clears the last one's.
*/
export function useStockActions() {
  const add = useAddStock();
  const count = useCountStock();
  const change = (by: number) => (id: string) => {
    add.reset();
    count.reset();
    count.mutate({ id: Number(id), by });
  };
  return {
    add: (body: AddMealStock) => {
      add.reset();
      count.reset();
      add.mutate(body);
    },
    use: change(-1),
    more: change(1),
    failure: add.error ?? count.error,
  };
}

import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { useChange } from '@/lib/useChange';
import type { MoneyCategoryKindInput } from '@/lib/wire';
import { moneyKeys } from './useBudget';

/**
Each category of this month as spending money or money that builds up, for
a parent to sort.
*/
export function useMoneyKinds() {
  return useQuery({
    queryKey: moneyKeys.sub('kinds'),
    queryFn: () => api('GET /money/categories'),
    retry: false,
  });
}

/**
Says whether a category is spending money or builds up, or leaves it to its
target again. Takes the category's id under Admin, Visibility.
*/
export function useSetMoneyKind() {
  return useChange(
    'PUT /money/categories/{ref}/kind',
    ({ id, kind }: MoneyCategoryKindInput & { id: string }) => ({
      path: { ref: id.replace(/^money\.category\./, '') },
      body: { kind },
    }),
  );
}

/**
Each category a linked budget tile can show, for the gallery: its name, and
the budget app's own id as the tile's setting.
*/
export function useLinkedBudgetChoices() {
  const { data } = useMoneyKinds();
  return (data?.categories ?? []).map((category) => {
    const reference = category.id.replace(/^money\.category\./, '');
    return {
      id: `money.linked:${reference}`,
      label: category.name,
      settings: { ref: reference },
    };
  });
}

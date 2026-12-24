import { useQueries } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { GoalChoice, GoalTypeField } from '@/lib/wire';
import { goalKeys } from './goalKeys';

/**
What a parent may pick for each list field of an offered goal type, as the offering module shows
it to this reader. A switch has no list. Nothing is asked for a built-in type or before one is
chosen; a field whose list is not back yet has none here.
*/
export function useOfferedChoices(
  typeKey: string,
  fields: readonly GoalTypeField[],
): Record<string, readonly GoalChoice[]> {
  const lists = fields.filter((field) => field.kind !== 'switch');
  return useQueries({
    queries: lists.map((field) => ({
      queryKey: goalKeys.sub('choices', { key: typeKey, field: field.key }),
      queryFn: () =>
        api('GET /goal-types/{key}/fields/{field}/choices', {
          path: { key: typeKey, field: field.key },
        }),
    })),
    combine: (results) =>
      Object.fromEntries(
        lists.map((field, index) => [field.key, results[index]?.data?.choices ?? []]),
      ),
  });
}

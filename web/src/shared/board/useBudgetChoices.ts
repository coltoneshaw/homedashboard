import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const money = keysFor('money');

/**
The budget categories a parent may link to a project, each with the budget
app's own id as ref. The same read as the money module's sorting list, so the
two share one answer.
*/
export function useBudgetChoices() {
  return useQuery({
    queryKey: money.sub('kinds'),
    queryFn: () => api('GET /money/categories'),
    select: (answer) =>
      answer.categories.map((category) => ({
        ref: category.id.replace(/^money\.category\./, ''),
        name: category.name,
      })),
    retry: false,
  });
}

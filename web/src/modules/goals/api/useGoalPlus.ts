import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { goalKeys } from './goalKeys';

/**
The numbers a reader may log in one tap from the dock's +. A wall or a link
reads an empty list.
*/
export function useGoalPlus() {
  return useQuery({
    queryKey: goalKeys.sub('plus'),
    queryFn: () => api('GET /goals/plus'),
  });
}

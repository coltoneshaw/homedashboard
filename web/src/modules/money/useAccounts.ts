import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { moneyKeys } from './useBudget';

/**
The open accounts as the server sends them to whoever is at this screen: a parent gets every balance, anyone else gets names and kinds, and only a flag that more is kept for parents.
*/
export function useAccounts() {
  return useQuery({
    queryKey: moneyKeys.sub('accounts'),
    queryFn: () => api('GET /money/accounts'),
  });
}

import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
What narrows the log; a part left out does not narrow.
*/
export interface LogFilter {
  module?: string;
  subject?: string;
  result?: 'ok' | 'failed';
  /**
  Lets in what worked and changed nothing.
  */
  routine?: true;
  limit: number;
}

/**
How often an open log asks again, for the routine entries nobody is told
about as they are written.
*/
const ASK_EVERY = 60_000;

/**
The log: what the dashboard did on its own, newest first.
*/
export function useLogs(filter: LogFilter) {
  return useQuery({
    queryKey: qk.logs.list({ ...filter, routine: filter.routine ? 1 : 0 }),
    queryFn: () => api('GET /logs', { query: { ...filter } }),
    placeholderData: (before) => before,
    refetchInterval: ASK_EVERY,
    retry: false,
  });
}

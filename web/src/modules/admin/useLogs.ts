import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { LogEntry } from '@/lib/wire';

/**
What narrows the log; a part left out does not narrow.
*/
export interface LogFilter {
  /**
  The levels let in, with commas between.
  */
  level: string;
  code?: string;
  source?: LogEntry['source'];
  module?: string;
  subject?: string;
  /**
  Words to find, or a request's id.
  */
  q?: string;
}

/**
How often an open log asks again: a request's line is written without
telling the screens.
*/
const ASK_EVERY = 30_000;

/**
The log: what the dashboard did, newest first.
*/
export function useLogs(filter: LogFilter, limit: number) {
  return useQuery({
    queryKey: qk.logs.list({ ...filter, limit }),
    queryFn: () => api('GET /logs', { query: { ...filter, limit } }),
    placeholderData: (before) => before,
    refetchInterval: ASK_EVERY,
    retry: false,
  });
}

/**
Where the log, narrowed the same way, is downloaded from as a file.
*/
export function exportAddress(filter: LogFilter): string {
  const query = new URLSearchParams({ ...filter });
  return `/api/v1/logs/export?${query.toString()}`;
}

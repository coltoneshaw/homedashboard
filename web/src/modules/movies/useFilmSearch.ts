import { useDebouncedValue } from '@mantine/hooks';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('movies');

/**
How long typing must pause before a search is sent, and the fewest letters
worth sending. The server allows few searches, so most keystrokes send none.
*/
const PAUSE_MS = 400;
const LEAST_LETTERS = 2;

/**
Searches the films for what is typed. Nothing is asked until typing has
paused and holds two letters or more. The last results stay while the next
ones load; a search that changed under a request leaves that answer unread,
since it belongs to another key. A refusal is the server's own sentence.
*/
export function useFilmSearch(typed: string) {
  const [paused] = useDebouncedValue(typed.trim(), PAUSE_MS);
  const isSearching = paused.length >= LEAST_LETTERS;
  const query = useQuery({
    queryKey: keys.list({ q: paused }),
    queryFn: () => api('GET /movies/films', { query: { q: paused } }),
    select: (answer) => answer.films,
    enabled: isSearching,
    placeholderData: keepPreviousData,
    retry: false,
  });
  return { query, isSearching, searched: paused };
}

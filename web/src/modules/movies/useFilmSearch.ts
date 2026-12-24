import { useDebouncedValue } from '@mantine/hooks';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, ApiError } from '@/lib/api';
import { readerTurn } from '@/lib/readerTurn';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('movies');
const gateKey = keys.sub('search-gate');

/**
How long typing must pause before a search is sent, the fewest letters worth
sending, and the most the server takes. The server allows few searches, so
most keystrokes send none.
*/
const PAUSE_MS = 400;
const LEAST_LETTERS = 2;
export const MOST_LETTERS = 80;

const TOO_MANY = 429;

/**
How long searching stays shut after the server says too many, when it names
no time of its own.
*/
const HOLD_SECONDS = 10;
const MS_IN_SECOND = 1000;

/**
Whether searching is shut because the server turned a search away, and what
it said.
*/
interface Gate {
  sentence?: string;
}

/**
Searches the films for what is typed. Nothing is asked until typing has
paused and holds two letters or more, and the text is cut to what the server
takes. The last results stay while the next ones load; an answer that
belongs to older text is never read, because it belongs to another key. After
the server says too many searches, no more are sent until its time (or ten
seconds) has passed, whatever is typed, and the tile says what the server said.
*/
export function useFilmSearch(typed: string) {
  const client = useQueryClient();
  const live = typed.trim().slice(0, MOST_LETTERS);
  const [paused] = useDebouncedValue(live, PAUSE_MS);
  const gate = useQuery<Gate>({
    queryKey: gateKey,
    queryFn: () => ({}),
    initialData: {},
    staleTime: Infinity,
  });
  const isHeld = gate.data.sentence !== undefined;
  const isSearching = live.length >= LEAST_LETTERS && paused.length >= LEAST_LETTERS;
  const query = useQuery({
    queryKey: keys.list({ q: paused }),
    queryFn: async () => {
      const turn = readerTurn(client);
      try {
        return await api('GET /movies/films', { query: { q: paused } });
      } catch (error: unknown) {
        // Held for whoever searched: not for someone who signed in since.
        if (error instanceof ApiError && error.status === TOO_MANY && turn === readerTurn(client)) {
          client.setQueryData<Gate>(gateKey, { sentence: error.message });
          const wait = (error.retryAfterSeconds ?? HOLD_SECONDS) * MS_IN_SECOND;
          setTimeout(() => {
            client.setQueryData<Gate>(gateKey, {});
          }, wait);
        }
        throw error;
      }
    },
    select: (answer) => ({ films: answer.films, isLive: answer.syncedAt !== undefined }),
    enabled: isSearching && !isHeld,
    placeholderData: keepPreviousData,
    retry: false,
  });
  return {
    query,
    searched: paused,
    isSearching,
    /**
    Text is typed that no answer is on its way for yet, or one is on its way.
    */
    isLoading: live.length >= LEAST_LETTERS && !isHeld && (live !== paused || query.isFetching),
    heldSentence: gate.data.sentence,
  };
}

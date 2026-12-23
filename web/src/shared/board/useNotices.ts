import { useQuery } from '@tanstack/react-query';
import { useChange } from '@/lib/useChange';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Notice, NoticeInput, NoticeList } from '@/lib/wire';
import { useRegistry } from './registry';

const none: readonly Notice[] = [];

/**
The feed as a query, for a page that shows its loading and error states.
*/
export function useNoticeList() {
  return useQuery({
    queryKey: qk.notices.all(),
    queryFn: () => api('GET /notices'),
    retry: false,
    // Shorter than the default: a notice can lapse by itself, with no event.
    staleTime: 30_000,
  });
}

/**
Everything the dashboard is telling the family right now. It is the one
feed: the dock, the faces and the alerts over the screen all read it, so
they cannot disagree. With no server there is nothing to tell, and a module
that is switched off tells nothing.
*/
export function useNotices(): readonly Notice[] {
  const { modules } = useRegistry();
  const notices = useNoticeList().data?.notices ?? none;
  // A module that is switched off says nothing.
  return notices.filter((notice) => modules.some((module) => module.id === notice.module));
}

/**
Takes one notice down, here at once and on every other screen as the server says so.
*/
export function useClearNotice() {
  return useChange('DELETE /notices/{id}', (id: number) => ({ path: { id } }), {
    meanwhile: {
      key: qk.notices.all(),
      apply: (held: NoticeList, id) => ({
        notices: held.notices.filter((notice) => notice.id !== id),
      }),
    },
  });
}

/**
Puts a notice up. Modules will raise their own from the server; this is for
Admin's test and for anything a person raises by hand.
*/
export function useRaiseNotice() {
  return useChange('POST /notices', (input: NoticeInput) => ({ body: input }));
}

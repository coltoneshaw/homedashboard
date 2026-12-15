import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Notice, NoticeInput, NoticeList } from '@/lib/wire';

const none: readonly Notice[] = [];

/**
The feed as a query, for a page that shows its loading and error states.
*/
export function useNoticeList() {
  return useQuery({
    queryKey: qk.notices.all(),
    queryFn: () => apiJson<NoticeList>('GET', '/notices'),
    retry: false,
    staleTime: 30_000,
  });
}

/**
Everything the dashboard is telling the family right now. It is the one
feed: the dock, the faces and the alerts over the screen all read it, so
they cannot disagree. With no server there is nothing to tell.
*/
export function useNotices(): readonly Notice[] {
  return useNoticeList().data?.notices ?? none;
}

/**
Takes one notice down, here at once and on every other screen as the server says so.
*/
export function useClearNotice() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiVoid('DELETE', `/notices/${String(id)}`),
    onMutate: (id) => {
      client.setQueryData<NoticeList>(qk.notices.all(), (previous) =>
        previous ? { notices: previous.notices.filter((notice) => notice.id !== id) } : previous,
      );
    },
    onSettled: () => client.invalidateQueries({ queryKey: qk.notices.all() }),
  });
}

/**
Puts a notice up. Modules will raise their own from the server; this is for
Admin's test and for anything a person raises by hand.
*/
export function useRaiseNotice() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: NoticeInput) => apiJson<Notice>('POST', '/notices', input),
    onSettled: () => client.invalidateQueries({ queryKey: qk.notices.all() }),
  });
}

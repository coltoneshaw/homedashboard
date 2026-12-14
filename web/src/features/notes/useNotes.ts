import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { CreateNote, Note, NoteList } from '@/lib/wire';

export function useNotes() {
  return useQuery({
    queryKey: qk.notes(),
    queryFn: () => apiJson<NoteList>('GET', '/notes'),
  });
}

export function useCreateNote() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateNote) => apiJson<Note>('POST', '/notes', input),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.notes() }),
  });
}

export function useDeleteNote() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiVoid('DELETE', `/notes/${String(id)}`),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.notes() }),
  });
}

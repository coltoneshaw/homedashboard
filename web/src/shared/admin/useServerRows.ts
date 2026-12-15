import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';

interface ServerRows<Data, Row extends { id: string }, Input> {
  /**
  The area's keys from `lib/queryKeys.ts`. A change refetches everything
  under them, here and, through the live updates, on every other screen.
  */
  keys: { all: () => readonly unknown[]; list: () => readonly unknown[] };
  /**
  The collection: "/people". A new row is POSTed to it; one row is PUT to
  and DELETEd from `path/{id}`, as `docs/api.md` lays URLs out.
  */
  path: string;
  /**
  Where the list is read from, when it is not the collection itself.
  */
  listPath?: string;
  /**
  The rows of the list's answer, as the section's table and form want them.
  */
  rowsOf: (data: Data) => readonly Row[];
  /**
  What is sent to add or change a row.
  */
  inputOf: (row: Row) => Input;
  /**
  Something more to send once the row is saved, such as a PIN that has an
  endpoint of its own. It is given the row as typed and the id it now has.
  */
  after?: (row: Row, id: string) => Promise<void>;
}

/**
A list a parent edits in Admin, kept by the server: the rows, and add, save
and remove in the shape `CrudAdmin` takes. It is the server-backed twin of
`rowActions`, so a section moves from sample rows to real ones by swapping
one for the other.
*/
export function useServerRows<Data, Row extends { id: string }, Input>({
  keys,
  path,
  listPath = path,
  rowsOf,
  inputOf,
  after,
}: ServerRows<Data, Row, Input>) {
  const client = useQueryClient();
  const rows = useQuery({
    queryKey: keys.list(),
    queryFn: () => apiJson<Data>('GET', listPath),
    select: rowsOf,
  });
  const change = useMutation({
    mutationFn: (run: () => Promise<void>) => run(),
    onSettled: () => client.invalidateQueries({ queryKey: keys.all() }),
  });
  const one = (id: string) => `${path}/${encodeURIComponent(id)}`;
  return {
    rows,
    /**
    Why the last change did not happen, in the server's words.
    */
    error: change.error,
    isSaving: change.isPending,
    /**
    Sends something else about a row (a button beside it) the same way.
    */
    run: (send: () => Promise<void>) => {
      change.mutate(send);
    },
    onAdd: (row: Row) => {
      change.mutate(async () => {
        const made = await apiJson<{ id: number | string }>('POST', path, inputOf(row));
        await after?.(row, String(made.id));
      });
    },
    onSave: (row: Row) => {
      change.mutate(async () => {
        await apiJson('PUT', one(row.id), inputOf(row));
        await after?.(row, row.id);
      });
    },
    onRemove: (id: string) => {
      change.mutate(() => apiVoid('DELETE', one(id)));
    },
  };
}

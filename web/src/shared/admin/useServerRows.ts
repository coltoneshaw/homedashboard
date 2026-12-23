import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

interface ServerRows<Data, Row extends { id: string }> {
  /**
  The area's keys from `lib/queryKeys.ts`. A change refetches everything
  under them, here and, through the live updates, on every other screen.
  */
  keys: { all: () => readonly unknown[]; list: () => readonly unknown[] };
  /**
  Reads the list: `() => api('GET /people/details')`.
  */
  list: () => Promise<Data>;
  /**
  The rows of the list's answer, as the section's table and form want them.
  */
  rowsOf: (data: Data) => readonly Row[];
  /**
  Adds a row and answers with the id it was given:
  `(row) => api('POST /people', { body: inputOf(row) })`.
  */
  create: (row: Row) => Promise<{ id: number | string }>;
  /**
  Changes a row: `(row) => api('PUT /people/{id}', { path: { id: Number(row.id) }, body: inputOf(row) })`.
  */
  update: (row: Row) => Promise<unknown>;
  /**
  Removes a row by its id.
  */
  remove: (id: string) => Promise<unknown>;
  /**
  Something more to send once the row is saved, such as a PIN that has an
  endpoint of its own. It is given the row as typed and the id it now has.
  */
  after?: (row: Row, id: string) => Promise<unknown>;
}

/**
A list a parent edits in Admin, kept by the server: the rows, and add, save
and remove in the shape `CrudAdmin` takes. It is the server-backed twin of
`rowActions`, so a section moves from sample rows to real ones by swapping
one for the other. The calls are written with `api()` where the section is,
so each is typed by its route.
*/
export function useServerRows<Data, Row extends { id: string }>({
  keys,
  list,
  rowsOf,
  create,
  update,
  remove,
  after,
}: ServerRows<Data, Row>) {
  const client = useQueryClient();
  const rows = useQuery({ queryKey: keys.list(), queryFn: list, select: rowsOf });
  // Adds, saves and removes answer to the form or question that sent them, so their refusal shows there.
  const send = useMutation({
    mutationFn: async (run: () => Promise<unknown>) => {
      await run();
    },
    onSettled: () => client.invalidateQueries({ queryKey: keys.all() }),
  });
  const change = useMutation({
    mutationFn: async (run: () => Promise<unknown>) => {
      await run();
    },
    onSettled: () => client.invalidateQueries({ queryKey: keys.all() }),
  });
  return {
    rows,
    /**
    Why the last button beside a row did not happen, in the server's words.
    An add or save that is refused is shown in its own form, and a remove
    that is refused in its own question.
    */
    error: change.error,
    isSaving: change.isPending || send.isPending,
    /**
    Sends something else about a row (a button beside it) the same way.
    */
    run: (send: () => Promise<unknown>) => {
      change.mutate(send);
    },
    onAdd: (row: Row) =>
      send.mutateAsync(async () => {
        const made = await create(row);
        await after?.(row, String(made.id));
      }),
    onSave: (row: Row) =>
      send.mutateAsync(async () => {
        await update(row);
        await after?.(row, row.id);
      }),
    onRemove: (id: string) => send.mutateAsync(() => remove(id)),
  };
}

import type { Query, QueryClient } from '@tanstack/react-query';
import { qk } from '@/lib/queryKeys';
import { isSameForEveryone } from '@/lib/sameAnswer';

/**
The person a client's answers were fetched for: null for nobody, undefined
before anyone has said. Kept per client, so each test's client starts fresh.
*/
const heldFor = new WeakMap<QueryClient, number | null>();

const sessionRoot = qk.session.all()[0];

function isTheirs(query: Query) {
  return query.queryKey[0] !== sessionRoot && !isSameForEveryone(query.state.data);
}

/**
Drops at once every answer that was sent to whoever was signed in here, when
the reader is now someone else. Who the screen is stays, and so does every
answer the server marked as the same for every reader (`lib/sameAnswer`): the
weather is the weather for anyone. Everything else goes, data and errors,
and a request on its way is called off, so nothing the new reader may not see
is drawn, not for one frame and not after a failed fetch. Marking it stale is
not enough: stale data is still drawn.

With `refetch`, what is on the screen is fetched again as the new reader;
until it comes, its tile draws its quiet placeholder. A sign-out on its way
fetches nothing (the server still honors the parent's cookie), and asks
again with `refetchDropped` once it is over.

It does nothing when the answers were already dropped for this reader, so
the sign-in, the session's own rule and a sign-out can each call it, unless
`isNewScreen`: a browser just enrolled or claimed is nobody before and after,
but everything it asked before was asked with no credential at all.
*/
export function dropWhatTheyWereSent(
  client: QueryClient,
  reader: number | null,
  { refetch, isNewScreen = false }: { refetch: boolean; isNewScreen?: boolean },
) {
  if (!isNewScreen && heldFor.get(client) === reader) return;
  heldFor.set(client, reader);
  const theirs = client.getQueryCache().findAll({ predicate: isTheirs });
  for (const query of theirs) query.reset();
  if (refetch) refetchDropped(client);
}

/**
Fetches again every answer on the screen that was dropped and has not come
back: after a sign-out is over, as the bare wall.
*/
export function refetchDropped(client: QueryClient) {
  void client.refetchQueries({
    type: 'active',
    predicate: (query) => query.queryKey[0] !== sessionRoot && query.state.data === undefined,
  });
}

/**
Says whose answers a client holds without dropping anything: the first time
the screen learns who it is, everything it fetched was fetched as them.
*/
export function holdFor(client: QueryClient, reader: number | null) {
  if (!heldFor.has(client)) heldFor.set(client, reader);
}

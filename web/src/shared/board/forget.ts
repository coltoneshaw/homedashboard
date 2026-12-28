import type { Query, QueryClient } from '@tanstack/react-query';
import { qk } from '@/lib/queryKeys';
import { nextReaderTurn } from '@/lib/readerTurn';
import { isSameForEveryone } from '@/lib/sameAnswer';
import { startSettling } from './settling';

/**
The reader a client's answers were fetched for (`readerOf`: a person and
their role), null for nobody, undefined before anyone has said. Kept per client, so each test's client starts fresh.
*/
const heldFor = new WeakMap<QueryClient, string | null>();

/**
Whether the null a client is held for is a real bare wall. A sign-out on its
way holds null too (`refetch: false`), but the server still honors the
parent's cookie then, so what answers in between is answered as the parent:
that is no bare wall, and nothing in the cache is the wall's own.
*/
const bareWallOf = new WeakMap<QueryClient, boolean>();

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
until it comes, the screen is settling (`startSettling`) and the shell draws
a calm veil over the board, so the empty tiles never show. A sign-out on its way
fetches nothing (the server still honors the parent's cookie), and drops
again with `again` once it is over: anything that answered in between (the
idle photos are still asked for) was answered as the parent.

It does nothing when the answers were already dropped for this reader, so
the sign-in, the session's own rule and a sign-out can each call it, unless
`again`: a sign-out that is over, or a browser just enrolled or claimed
(nobody before and after, but everything it asked before was asked with no
credential at all).
*/
export function dropWhatTheyWereSent(
  client: QueryClient,
  reader: string | null,
  { refetch, again = false }: { refetch: boolean; again?: boolean },
) {
  const before = heldFor.get(client);
  if (!again && before === reader) return;
  const wasBare = bareWallOf.get(client) === true;
  heldFor.set(client, reader);
  bareWallOf.set(client, reader === null && refetch);
  nextReaderTurn(client);
  const theirs = client.getQueryCache().findAll({ predicate: isTheirs });
  // Someone signs in at the bare wall: what is drawn is what the wall itself
  // was sent, which anyone standing there has already seen. It stays drawn
  // until each tile's new answer arrives, then is swapped in place. Only what
  // is drawn right now keeps its frame: an answer nobody is drawing (a page
  // not on screen) is dropped, so a page opened after the sign-in never draws
  // the wall's answer to the new reader. A request on its way was made before
  // the sign-in, so it is called off and asked again as the new reader. Only a
  // change away from a reader drops at once.
  if (refetch && !again && before === null && wasBare && reader !== null) {
    void client.cancelQueries({ predicate: isTheirs }, { revert: true });
    for (const query of theirs) if (query.getObserversCount() === 0) query.reset();
    void client.invalidateQueries({
      predicate: (query) =>
        query.queryKey[0] !== sessionRoot && !isSameForEveryone(query.state.data),
      refetchType: 'active',
    });
    return;
  }
  for (const query of theirs) query.reset();
  if (!refetch) return;
  // The pages the new reader may open come first: until they answer, a page
  // the last reader had open is still mounted, and what it asks for now would
  // be asked as someone who may not open it (a 403 drawn for a moment). The
  // shell mounts no page while it does not know (`isPagesKnown`), and the rest
  // is asked once they have answered, for whatever is on the screen then.
  const rest = () => {
    void client.refetchQueries({
      type: 'active',
      predicate: (query) => query.queryKey[0] !== sessionRoot && query.state.data === undefined,
    });
    startSettling(client);
  };
  const pages = client.getQueryCache().find({ queryKey: qk.modules.all(), exact: true });
  if (pages === undefined || pages.getObserversCount() === 0) {
    rest();
    return;
  }
  // A task later: the screen has drawn the new reader by then, so a page it
  // left is unmounted and asks nothing.
  const afterDrawn = () => {
    setTimeout(rest, 0);
  };
  void client
    .refetchQueries({ queryKey: qk.modules.all(), exact: true })
    .then(afterDrawn, afterDrawn);
  startSettling(client);
}

/**
Says whose answers a client holds without dropping anything: the first time
the screen learns who it is, everything it fetched was fetched as them.
*/
export function holdFor(client: QueryClient, reader: string | null) {
  if (heldFor.has(client)) return;
  heldFor.set(client, reader);
  bareWallOf.set(client, reader === null);
}

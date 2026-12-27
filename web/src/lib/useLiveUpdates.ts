import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';
import { API_PREFIX } from './api';
import { markStreamDown, markStreamUp } from './liveState';
import { askServerVersion, noteServerVersion } from './newVersion';
import { qk } from './queryKeys';
import type { Board, LiveChange, LiveHello } from './wire';

function topicsOf(data: unknown): readonly string[] {
  if (typeof data !== 'string') return [];
  try {
    const change = JSON.parse(data) as Partial<LiveChange>;
    return Array.isArray(change.topics) ? change.topics : [];
  } catch {
    return [];
  }
}

/**
Whether a board the server sent holds a tile whose showWhen asks the module
`topic`: the part of its key before the dot. Its answer may have changed.
*/
function doesAsk(data: unknown, topic: string): boolean {
  const items = (data as Partial<Board> | undefined)?.items;
  return (
    Array.isArray(items) &&
    items.some(({ showWhen }) => showWhen?.ask.key.split('.', 1)[0] === topic)
  );
}

const RETRY_FIRST = 1000;
const RETRY_MOST = 30_000;
/**
EventSource.CLOSED: the browser has given up on the stream and will not try again.
*/
const CLOSED = 2;
/**
The server pings every 20 seconds; a stream silent this long is dead even if
the browser has not noticed, as after a laptop sleeps.
*/
const SILENT_FOR = 65_000;

/**
Keeps this screen in step with the others. The server says which areas
changed, never what changed; each area is a query-key root, and everything
held under it is fetched again with this screen's own permissions.

Whatever happened while the stream was down was missed, so every `hello`
after the first refetches the lot. The browser reconnects a stream that
merely dropped, but gives up for good on an answer that is not a stream: a
502 from a proxy while the server restarts, or a refusal. Then this opens it
again, after about one second, then two, four, and so on up to thirty
(each a random half to whole of that), and at once
when the screen wakes: shown again, focused or back online. A stream
silent past three pings is opened again too. Waking also asks
the server's version, for a screen that slept through the stream's word.
It is not opened for a browser nobody has enrolled, and is opened when that
browser is, after a claim finishes.

The server sends each connection only the events its reader may know of
(a parents-only notice goes to a parent's connection alone), and decides
the reader when the stream opens. So `reader`, who the screen is (its
session's kind and person, from the shell), reopens the stream once when it
changes: a parent who signs in starts hearing what is for parents, and the
screen stops hearing it when they sign out or their PIN runs out. Unknown
(the session not yet answered) keeps whatever stream is open. A parent's PIN
sent with one write changes no session and never reopens the stream, except at a
bare screen, where the pad signs that parent in and the stream reopens for them.
*/
export function useLiveUpdates(isEnrolled = true, reader?: string) {
  const client = useQueryClient();
  const reopen = useRef<() => void>(undefined);
  const lastReader = useRef(reader);
  useEffect(() => {
    if (reader === undefined) return;
    const was = lastReader.current;
    lastReader.current = reader;
    if (was !== undefined && was !== reader) reopen.current?.();
  }, [reader]);
  useEffect(() => {
    if (!isEnrolled || typeof EventSource === 'undefined') return;
    let stream: EventSource | undefined;
    let retry: ReturnType<typeof setTimeout> | undefined;
    let wait = RETRY_FIRST;
    let hasConnected = false;
    // A stream opened for a new reader: its first hello needs no refetch,
    // because signing in or out has just fetched everything as that reader.
    let isNewReader = false;
    let heardAt = Date.now();
    const heard = () => {
      heardAt = Date.now();
    };
    // Anything the server sent proves the stream is up.
    const alive = () => {
      heard();
      markStreamUp();
    };
    const onHello = (event: Event) => {
      alive();
      wait = RETRY_FIRST;
      if (event instanceof MessageEvent && typeof event.data === 'string') {
        try {
          const hello = JSON.parse(event.data) as Partial<LiveHello>;
          if (typeof hello.version === 'string') noteServerVersion(hello.version);
        } catch {
          // A hello without a version says nothing about one.
        }
      }
      if (hasConnected && !isNewReader) void client.invalidateQueries();
      hasConnected = true;
      isNewReader = false;
    };
    const onChange = (event: MessageEvent) => {
      alive();
      for (const topic of topicsOf(event.data)) {
        void client.invalidateQueries({ queryKey: [topic] });
        // A board asks again when the module a showWhen tile reads changes.
        const boards = client.getQueryCache().findAll({ queryKey: qk.dashboard.all() });
        for (const query of boards) {
          if (doesAsk(query.state.data, topic))
            void client.invalidateQueries({ queryKey: query.queryKey, exact: true });
        }
      }
    };
    const onError = () => {
      markStreamDown(Date.now());
      // A new reader's stream that fails before its hello has missed things.
      isNewReader = false;
      if (retry !== undefined || stream?.readyState !== CLOSED) return;
      // Between half the wait and all of it, so screens that lost the same
      // server do not all come back in the same instant.
      retry = setTimeout(open, wait / 2 + (Math.random() * wait) / 2);
      wait = Math.min(wait * 2, RETRY_MOST);
    };
    const shut = () => {
      if (!stream) return;
      stream.removeEventListener('hello', onHello);
      stream.removeEventListener('change', onChange);
      stream.removeEventListener('error', onError);
      stream.removeEventListener('ping', alive);
      stream.close();
      stream = undefined;
    };
    function open() {
      clearTimeout(retry);
      retry = undefined;
      shut();
      stream = new EventSource(`${API_PREFIX}/events`);
      stream.addEventListener('hello', onHello);
      stream.addEventListener('change', onChange);
      stream.addEventListener('error', onError);
      stream.addEventListener('ping', alive);
      heard();
    }
    const isSilent = () => Date.now() - heardAt > SILENT_FOR;
    const onWake = () => {
      if (document.visibilityState === 'hidden') return;
      void askServerVersion();
      if (retry === undefined && stream?.readyState !== CLOSED && !isSilent()) return;
      if (isSilent()) markStreamDown(heardAt + SILENT_FOR);
      wait = RETRY_FIRST;
      open();
    };
    // A new reader gets a stream of its own, at once. One already waiting to
    // be opened again will be opened as the new reader, so it keeps its wait.
    reopen.current = () => {
      if (retry !== undefined) return;
      isNewReader = true;
      open();
    };
    open();
    const watch = setInterval(() => {
      if (retry !== undefined || !isSilent()) return;
      markStreamDown(heardAt + SILENT_FOR);
      open();
    }, 20_000);
    document.addEventListener('visibilitychange', onWake);
    addEventListener('focus', onWake);
    addEventListener('online', onWake);
    return () => {
      document.removeEventListener('visibilitychange', onWake);
      removeEventListener('focus', onWake);
      removeEventListener('online', onWake);
      clearInterval(watch);
      clearTimeout(retry);
      shut();
      markStreamUp();
      reopen.current = undefined;
    };
  }, [client, isEnrolled]);
}

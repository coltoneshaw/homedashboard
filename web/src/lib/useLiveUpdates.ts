import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { API_PREFIX } from './api';
import { noteServerVersion } from './newVersion';
import type { LiveChange, LiveHello } from './wire';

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
Keeps this screen in step with the others. The server says which areas
changed, never what changed; each area is a query-key root, and everything
held under it is fetched again with this screen's own permissions.

The browser reconnects a dropped stream by itself. Whatever happened while
it was down was missed, so every `hello` after the first refetches the lot.
A screen that is not let in gets a refusal, and the browser stops asking:
so it is not opened for a browser nobody has enrolled, and is opened when that
browser is, after a claim finishes.
*/
export function useLiveUpdates(isEnrolled = true) {
  const client = useQueryClient();
  useEffect(() => {
    if (!isEnrolled || typeof EventSource === 'undefined') return;
    const stream = new EventSource(`${API_PREFIX}/events`);
    let hasConnected = false;
    const onHello = (event: Event) => {
      if (event instanceof MessageEvent && typeof event.data === 'string') {
        try {
          const hello = JSON.parse(event.data) as Partial<LiveHello>;
          if (typeof hello.version === 'string') noteServerVersion(hello.version);
        } catch {
          // A hello without a version says nothing about one.
        }
      }
      if (hasConnected) void client.invalidateQueries();
      hasConnected = true;
    };
    const onChange = (event: MessageEvent) => {
      for (const topic of topicsOf(event.data)) {
        void client.invalidateQueries({ queryKey: [topic] });
      }
    };
    stream.addEventListener('hello', onHello);
    stream.addEventListener('change', onChange);
    return () => {
      stream.removeEventListener('hello', onHello);
      stream.removeEventListener('change', onChange);
      stream.close();
    };
  }, [client, isEnrolled]);
}

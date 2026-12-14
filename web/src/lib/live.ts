/**
The live-update stream: one EventSource telling this page what changed.

The stream carries no data, only the names of what to ask for again, so
nothing private crosses it and every screen refetches with its own
permissions. Started once, by app/LiveUpdates.
*/
import type { QueryClient } from '@tanstack/react-query';
import type { LiveChange, LiveHello } from './wire';

const STREAM_URL = '/api/v1/events';

/**
Screens assembled from several areas. Any change may move them, so they are
asked for again on every event and the server never lists them.
*/
const ALWAYS = ['today', 'dashboard', 'reset', 'people'];

/**
The server pings every 20 seconds. Three missed pings means the connection is
dead in a way the browser has not noticed (a proxy holding it open), so it is
replaced.
*/
const SILENCE_MS = 65_000;

interface LiveOptions {
  client: QueryClient;
  /**
  The version this page loaded with.
  */
  version: string;
  /**
  Called when the server says it is a different version: a deploy happened,
  and the kiosk picks it up by loading the page again.
  */
  reload: () => void;
}

/**
The event's JSON, or undefined when it is not JSON at all.
*/
function decode(event: MessageEvent<unknown>): unknown {
  if (typeof event.data !== 'string') return undefined;
  try {
    return JSON.parse(event.data) as unknown;
  } catch {
    return undefined;
  }
}

function isHello(value: unknown): value is LiveHello {
  return typeof value === 'object' && value !== null && 'version' in value;
}

function isChange(value: unknown): value is LiveChange {
  return (
    typeof value === 'object' && value !== null && 'topics' in value && Array.isArray(value.topics)
  );
}

/**
Opens the stream and keeps it open. Returns the function that closes it.
*/
export function startLive({ client, version, reload }: LiveOptions): () => void {
  let source: EventSource | undefined;
  let watchdog: ReturnType<typeof setTimeout> | undefined;
  let isLost = false;
  let isStopped = false;

  const heard = () => {
    clearTimeout(watchdog);
    watchdog = setTimeout(replace, SILENCE_MS);
  };

  const connect = () => {
    const stream = new EventSource(STREAM_URL);
    source = stream;

    stream.addEventListener('open', () => {
      heard();
      // Whatever happened while the stream was down was never announced.
      if (!isLost) {
        return;
      }

      isLost = false;
      void client.invalidateQueries();
    });
    stream.addEventListener('error', () => {
      isLost = true;
    });
    stream.addEventListener('hello', (event: MessageEvent<unknown>) => {
      heard();
      const hello = decode(event);
      if (isHello(hello) && hello.version !== version) reload();
    });
    stream.addEventListener('change', (event: MessageEvent<unknown>) => {
      heard();
      const change = decode(event);
      if (!isChange(change)) return;
      const roots = new Set([...change.topics, ...ALWAYS]);
      for (const root of roots) {
        void client.invalidateQueries({ queryKey: [root] });
      }
    });
    stream.addEventListener('ping', (event: MessageEvent<unknown>) => {
      // A ping only has to arrive; one that does not parse is not a ping.
      if (decode(event) !== undefined) heard();
    });
    heard();
  };

  function replace(): void {
    source?.close();
    isLost = true;
    if (!isStopped) connect();
  }

  connect();
  return () => {
    isStopped = true;
    clearTimeout(watchdog);
    source?.close();
  };
}

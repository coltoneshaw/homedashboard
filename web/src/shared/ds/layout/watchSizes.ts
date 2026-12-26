import { flushSync } from 'react-dom';

type Handler = () => void;

const handlers = new Map<Element, Set<Handler>>();
const shared: { observer?: ResizeObserver } = {};

function sized(entries: ResizeObserverEntry[]) {
  const due = new Set<Handler>();
  for (const entry of entries) {
    const set = handlers.get(entry.target);
    if (set) for (const each of set) due.add(each);
  }
  if (due.size === 0) return;
  flushSync(() => {
    for (const each of due) each();
  });
}

/**
One ResizeObserver for every fitted list on the page. The handlers of all
the sizes that changed in a frame run in one flushSync: each reads its sizes
first, and the lists they refit are drawn in one render before the browser
paints. A tile that grew is never painted with the rows its old size had room
for, and a board of many lists still commits once a frame, not once a list.
*/
export function watchSizes(elements: readonly Element[], handler: Handler): () => void {
  // No ResizeObserver (a test, an old browser): nothing to watch, nothing to stop.
  if (typeof ResizeObserver === 'undefined') return () => undefined;
  shared.observer ??= new ResizeObserver(sized);
  const observer = shared.observer;
  for (const element of elements) {
    let set = handlers.get(element);
    if (!set) {
      set = new Set();
      handlers.set(element, set);
      observer.observe(element);
    }
    set.add(handler);
  }
  return () => {
    for (const element of elements) {
      const set = handlers.get(element);
      if (!set) continue;
      set.delete(handler);
      if (set.size > 0) continue;
      handlers.delete(element);
      observer.unobserve(element);
    }
    if (handlers.size > 0 || shared.observer !== observer) return;
    observer.disconnect();
    delete shared.observer;
  };
}

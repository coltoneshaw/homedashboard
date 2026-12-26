import { vi } from 'vitest';

interface Watch {
  callback: (entries: { target: Element }[]) => void;
  targets: Set<Element>;
}

/**
Stands in for ResizeObserver so a test can say a size changed: `sized(isSized)`
calls every observer that watches a matching element, with those elements as
its entries, as the browser does. Without `isSized`, every watched element.
*/
export function stubResizeObservers() {
  const watches: Watch[] = [];
  vi.stubGlobal(
    'ResizeObserver',
    class {
      private readonly watch: Watch;
      constructor(callback: Watch['callback']) {
        this.watch = { callback, targets: new Set() };
        watches.push(this.watch);
      }
      observe(target: Element) {
        this.watch.targets.add(target);
      }
      unobserve(target: Element) {
        this.watch.targets.delete(target);
      }
      disconnect() {
        this.watch.targets.clear();
      }
    },
  );
  return {
    sized(isSized: (target: Element) => boolean = () => true) {
      for (const watch of watches) {
        const hit = [...watch.targets].filter((target) => isSized(target));
        if (hit.length > 0) watch.callback(hit.map((target) => ({ target })));
      }
    },
  };
}

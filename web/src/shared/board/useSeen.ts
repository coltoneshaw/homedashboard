import { startTransition, useState } from 'react';

/**
Whether an element has come near the screen yet, and the ref that watches
it. Once seen it stays seen. Where nothing can watch (a test), everything
counts as seen at once.
*/
export function useSeen() {
  const [isSeen, setSeen] = useState(!('IntersectionObserver' in globalThis));
  const watch = (node: Element | null) => {
    if (node === null || isSeen) return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.every((entry) => !entry.isIntersecting)) return;
        // Drawn after what is already on screen, never holding it back.
        startTransition(() => {
          setSeen(true);
        });
        observer.disconnect();
      },
      // A little ahead of the scroll, so a picture is there as it comes in.
      // One screen ahead, so a picture is ready before it scrolls in.
      { rootMargin: '100%' },
    );
    observer.observe(node);
    return () => {
      observer.disconnect();
    };
  };
  return { watch, isSeen };
}

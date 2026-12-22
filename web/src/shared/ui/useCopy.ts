import { useEffect, useRef, useState } from 'react';

const COPIED_FOR = 2000;

/**
Puts text on the clipboard: the browser's API where it has one, a hidden
field and the old copy command where it does not (a screen on plain http).
Says it copied for a moment. It keeps and logs nothing of what it copies.
*/
export function useCopy(text: string) {
  const [isCopied, setIsCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(
    () => () => {
      clearTimeout(timer.current);
    },
    [],
  );
  const copy = async () => {
    let isDone: boolean;
    try {
      await navigator.clipboard.writeText(text);
      isDone = true;
    } catch {
      const field = document.createElement('textarea');
      field.value = text;
      field.setAttribute('readonly', '');
      field.style.position = 'fixed';
      field.style.opacity = '0';
      document.body.append(field);
      field.select();
      try {
        // eslint-disable-next-line @typescript-eslint/no-deprecated -- the fallback for a page the clipboard API refuses
        isDone = document.execCommand('copy');
      } catch {
        isDone = false;
      }
      field.remove();
    }
    if (!isDone) return;
    setIsCopied(true);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setIsCopied(false);
    }, COPIED_FOR);
  };
  return { isCopied, copy };
}

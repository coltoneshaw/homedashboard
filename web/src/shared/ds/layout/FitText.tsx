import { Box } from '@mantine/core';
import { useLayoutEffect, useRef, type ReactNode } from 'react';
import { pick } from '../internal/pick';
import { afterFonts } from './afterFonts';
import classes from './FitText.module.css';

const SMALLEST = 8;

/**
Whether the words, drawn at `size` pixels, fit their box without being cut.
*/
function isFitAt(outer: HTMLElement, inner: HTMLElement, size: number): boolean {
  inner.style.fontSize = `${String(size)}px`;
  return inner.scrollHeight <= outer.clientHeight && inner.scrollWidth <= outer.clientWidth;
}

/**
The largest whole pixel size, from 8 to `largest`, at which the words fit.
*/
function grow(outer: HTMLElement, inner: HTMLElement, largest: number) {
  if (outer.clientHeight === 0 || outer.clientWidth === 0) {
    inner.style.fontSize = '';
    return;
  }
  let low = SMALLEST;
  let high = largest;
  while (low < high) {
    const middle = Math.ceil((low + high) / 2);
    if (isFitAt(outer, inner, middle)) low = middle;
    else high = middle - 1;
  }
  inner.style.fontSize = `${String(low)}px`;
}

interface FitTextProperties {
  /**
  What grows. Size its parts in `em`: they keep their sizes to each other.
  */
  children: ReactNode;
  /**
  The largest size, in pixels, the words are drawn at.
  */
  largest?: number;
  /**
  Changes when what is drawn does, so the size is worked out again.
  */
  signature: string;
}

/**
Words that grow to the largest size at which all of them fit the room they
are given, and shrink when the room does. It takes what is left of its tile
(flex 1) and never scrolls or cuts. A box with no height yet draws the words
at the size around them.
*/
export function FitText({ children, largest = 400, signature }: FitTextProperties) {
  const room = useRef<HTMLDivElement>(null);
  const words = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const outer = room.current;
    const inner = words.current;
    if (outer === null || inner === null) return;
    const again = () => {
      grow(outer, inner, largest);
    };
    again();
    const stopFonts = afterFonts(again);
    if (typeof ResizeObserver === 'undefined') return stopFonts;
    const observer = new ResizeObserver(again);
    observer.observe(outer);
    return () => {
      stopFonts();
      observer.disconnect();
    };
  }, [largest, signature]);

  return (
    <Box ref={room} className={pick(classes, 'room')}>
      <Box ref={words} className={pick(classes, 'words')} data-fits>
        {children}
      </Box>
    </Box>
  );
}

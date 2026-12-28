import { useEffect, useRef, useState } from 'react';

// Where the cursor goes after the next draw of a list of rows: the first field of the
// row whose `rowAttribute` is the target, or the add button marked with `addAttribute`.
// Gives the box to put the rows in and `focus(target)`.
export function useRowFocus(rowAttribute: string, addAttribute: string) {
  const box = useRef<HTMLDivElement>(null);
  const [goTo, setGoTo] = useState<{ target: number | 'add' }>();
  useEffect(() => {
    if (!goTo) return;
    const where =
      goTo.target === 'add'
        ? `[${addAttribute}]`
        : `[${rowAttribute}="${String(goTo.target)}"] :is(input, select, textarea)`;
    box.current?.querySelector<HTMLElement>(where)?.focus();
  }, [goTo, rowAttribute, addAttribute]);
  const focus = (target: number | 'add') => {
    setGoTo({ target });
  };
  return { box, focus };
}

// A row's name as a heading: "set" is "Set".
export function rowTitle(rowName: string): string {
  return rowName.charAt(0).toUpperCase() + rowName.slice(1);
}

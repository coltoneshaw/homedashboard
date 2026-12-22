import { useState } from 'react';

const KEY = 'home.chimes.got';
const KEEP = 50;

function load(): readonly string[] {
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(KEY) ?? 'null');
    return Array.isArray(raw)
      ? (raw as unknown[]).filter((each): each is string => typeof each === 'string')
      : [];
  } catch {
    return [];
  }
}

/**
The chimes someone pressed Got it on, kept in this browser so the card does
not come back after a reload. Never throws; storage that is full or off just
means the card can return on a reload.
*/
export function useGotChimes() {
  const [got, setGot] = useState<readonly string[]>(load);
  return {
    isGot: (key: string) => got.includes(key),
    markGot: (key: string) => {
      const next = [...got.filter((each) => each !== key), key].slice(-KEEP);
      setGot(next);
      try {
        localStorage.setItem(KEY, JSON.stringify(next));
      } catch {
        // The card stays down until the page is reloaded.
      }
    },
  };
}

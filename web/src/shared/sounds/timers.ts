import { useSyncExternalStore } from 'react';

/**
One timer on the wall. Timers live in this browser only: the wall that
started one is the wall that rings.
*/
export interface Timer {
  id: string;
  name: string;
  /**
  How long it was set for, in milliseconds.
  */
  totalMs: number;
  /**
  When it rings, as a clock time in milliseconds. While paused, not used.
  */
  endsAt: number;
  /**
  Milliseconds left when it was paused; present only while paused.
  */
  pausedLeft?: number;
}

const KEY = 'home.timers';
const MINUTE = 60_000;

/**
Reads what was stored. Never throws: anything wrong is left out.
*/
export function parseTimers(raw: unknown): readonly Timer[] {
  if (!Array.isArray(raw)) return [];
  const timers: Timer[] = [];
  for (const item of raw as unknown[]) {
    if (typeof item !== 'object' || item === null) continue;
    const t = item as Record<string, unknown>;
    if (
      typeof t['id'] !== 'string' ||
      typeof t['name'] !== 'string' ||
      typeof t['totalMs'] !== 'number' ||
      typeof t['endsAt'] !== 'number' ||
      !(t['totalMs'] > 0)
    ) {
      continue;
    }
    const paused = t['pausedLeft'];
    timers.push({
      id: t['id'],
      name: t['name'],
      totalMs: t['totalMs'],
      endsAt: t['endsAt'],
      ...(typeof paused === 'number' && paused >= 0 && { pausedLeft: paused }),
    });
  }
  return timers;
}

function load(): readonly Timer[] {
  try {
    return parseTimers(JSON.parse(localStorage.getItem(KEY) ?? 'null'));
  } catch {
    return [];
  }
}

const memory: { held: readonly Timer[] | undefined; counter: number } = {
  held: undefined,
  counter: 0,
};
const listeners = new Set<() => void>();

function current(): readonly Timer[] {
  memory.held ??= load();
  return memory.held;
}

function set(next: readonly Timer[]) {
  memory.held = next;
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    // Storage full or off: the timers still run until the page is reloaded.
  }
  for (const listener of listeners) listener();
}

/**
Forgets what was held in memory so the next read comes from storage. For tests.
*/
export function resetTimers() {
  memory.held = undefined;
  for (const listener of listeners) listener();
}

/**
Milliseconds left on a timer at a moment, never below zero.
*/
export function leftOn(timer: Timer, now: number): number {
  // A clock read a moment before the timer began never shows more than it was set for.
  return Math.max(0, Math.min(timer.totalMs, timer.pausedLeft ?? timer.endsAt - now));
}

/**
True when a timer has run out and is waiting for someone to stop it.
*/
export function isRinging(timer: Timer, now: number): boolean {
  return timer.pausedLeft === undefined && timer.endsAt <= now;
}

/**
"7:42" for what is left, "0:00" when it is done.
*/
export function clockOf(ms: number): string {
  const seconds = Math.ceil(ms / 1000);
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const rest = String(seconds % 60).padStart(2, '0');
  return hours > 0 ? `${hours}:${String(minutes).padStart(2, '0')}:${rest}` : `${minutes}:${rest}`;
}

export const timerActions = {
  start(name: string, minutes: number, now = Date.now()) {
    const totalMs = Math.round(minutes * MINUTE);
    memory.counter += 1;
    set([...current(), { id: `${now}-${memory.counter}`, name, totalMs, endsAt: now + totalMs }]);
  },
  pause(id: string, now = Date.now()) {
    set(
      current().map((t) =>
        t.id === id && t.pausedLeft === undefined ? { ...t, pausedLeft: leftOn(t, now) } : t,
      ),
    );
  },
  resume(id: string, now = Date.now()) {
    set(
      current().map((t) => {
        if (t.id !== id || t.pausedLeft === undefined) return t;
        const { pausedLeft, ...rest } = t;
        return { ...rest, endsAt: now + pausedLeft };
      }),
    );
  },
  addMinute(id: string, now = Date.now()) {
    set(
      current().map((t) => {
        if (t.id !== id) return t;
        const totalMs = t.totalMs + MINUTE;
        return t.pausedLeft === undefined
          ? { ...t, totalMs, endsAt: Math.max(t.endsAt, now) + MINUTE }
          : { ...t, totalMs, pausedLeft: t.pausedLeft + MINUTE };
      }),
    );
  },
  /**
  Cancels a running timer, or stops one that is ringing.
  */
  remove(id: string) {
    set(current().filter((t) => t.id !== id));
  },
};

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Every timer on this wall, in the order they were started.
*/
export function useTimers(): readonly Timer[] {
  return useSyncExternalStore(subscribe, current);
}

import { useSyncExternalStore } from 'react';

type Context = AudioContext;

const state: { context: Context | undefined; isUnlocked: boolean } = {
  context: undefined,
  isUnlocked: false,
};
const listeners = new Set<() => void>();

function tell() {
  for (const listener of listeners) listener();
}

/**
Turns sound on. A browser only lets a page play sound after a touch, so the
first touch anywhere calls this. 
*/
export function unlockAudio(): void {
  if (state.isUnlocked) return;
  try {
    // A browser without AudioContext throws here, and the cards keep showing.
    state.context = new AudioContext();
    void state.context.resume();
    state.isUnlocked = true;
    tell();
  } catch {
    // This browser has no sound to turn on.
  }
}

/**
Forgets the unlock. For tests.
*/
export function lockAudio() {
  state.context = undefined;
  state.isUnlocked = false;
  tell();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
True once someone has touched the screen and the browser allows sound.
*/
export function useIsUnlocked(): boolean {
  return useSyncExternalStore(subscribe, () => state.isUnlocked);
}

/**
Plays a short tone. `chime` is two soft notes; `alarm` is three sharp ones.
Does nothing before the unlock.
*/
export function play(kind: 'chime' | 'alarm') {
  const { context } = state;
  if (context === undefined || !state.isUnlocked) return;
  const notes = kind === 'chime' ? [660, 880] : [880, 880, 880];
  const gap = kind === 'chime' ? 0.35 : 0.22;
  const start = context.currentTime;
  for (const [index, hz] of notes.entries()) {
    const osc = context.createOscillator();
    const gain = context.createGain();
    osc.type = kind === 'chime' ? 'sine' : 'square';
    osc.frequency.value = hz;
    const at = start + index * gap;
    gain.gain.setValueAtTime(0.0001, at);
    gain.gain.exponentialRampToValueAtTime(0.25, at + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, at + gap - 0.03);
    osc.connect(gain).connect(context.destination);
    osc.start(at);
    osc.stop(at + gap);
  }
}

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
Makes the one shared context and keeps `isUnlocked` true exactly while it is running: the browser
lets it run after a tap, or from the start on a kiosk started with its autoplay flag. A context
that goes back to suspended locks again, so the pill returns. Without the flag it stays suspended
until a tap, as before. A browser without AudioContext throws here, and the cards keep showing.
*/
function shared(): Context | undefined {
  if (state.context) return state.context;
  try {
    const context = new AudioContext();
    state.context = context;
    context.addEventListener('statechange', () => {
      setUnlocked(context.state === 'running');
    });
    return context;
  } catch {
    return undefined;
  }
}

function setUnlocked(isUnlocked: boolean) {
  if (state.isUnlocked === isUnlocked) return;
  state.isUnlocked = isUnlocked;
  tell();
}

/**
Looks at the context on load: asks it to run, and counts it as unlocked when it is. On a kiosk with
the autoplay flag it runs at once and the pill never shows; elsewhere it stays suspended until a tap.
*/
export function watchAudio(): void {
  const context = shared();
  if (context === undefined) return;
  void context.resume().catch(() => undefined);
  // Only ever raises: a tap already counted stays, and the statechange listener lowers it.
  if (context.state === 'running') setUnlocked(true);
}

/**
Turns sound on. A browser only lets a page play sound after a touch, so the
first touch anywhere calls this.
*/
export function unlockAudio(): void {
  if (state.isUnlocked) return;
  const context = shared();
  if (context === undefined) return;
  void context.resume().catch(() => undefined);
  // A tap is what lets it run: counted at once, and the context's own state corrects it.
  setUnlocked(true);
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

/**
A sound that is playing: stop it, or wait for it to end (it ends on its own or when stopped).
*/
export interface Playing {
  stop: () => void;
  ended: Promise<void>;
}

/**
Plays recorded sound (a WAV the server made) through the same shared context as the tones, never
through an audio element on a blob: the page's security policy has no media source, so a blob
URL is blocked, and the decoded buffer needs no change to it. A tap that calls this is also the
unlock, so the first press both unlocks and speaks. Gives nothing when this browser has no sound
or the bytes do not decode.
*/
export async function playBytes(blob: Blob): Promise<Playing | undefined> {
  unlockAudio();
  const { context } = state;
  if (context === undefined) return undefined;
  try {
    const decoded = await context.decodeAudioData(await blob.arrayBuffer());
    const source = context.createBufferSource();
    source.buffer = decoded;
    source.connect(context.destination);
    const ended = new Promise<void>((done) => {
      source.addEventListener('ended', () => {
        done();
      });
    });
    source.start();
    return {
      stop: () => {
        try {
          source.stop();
        } catch {
          // Already ended: nothing to stop.
        }
      },
      ended,
    };
  } catch {
    return undefined;
  }
}

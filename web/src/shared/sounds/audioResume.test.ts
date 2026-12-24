import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { lockAudio, play, unlockAudio, useIsUnlocked, watchAudio } from './audio';

/**
A context whose state the test sets, and that writes down the tones it was asked for.
*/
function fakeContext(first: 'running' | 'suspended') {
  const listeners: (() => void)[] = [];
  const made = { tones: 0 };
  const context = {
    state: first,
    currentTime: 0,
    destination: {},
    resume: vi.fn(() => Promise.resolve()),
    addEventListener: (_type: string, listener: () => void) => {
      listeners.push(listener);
    },
    createOscillator: () => {
      made.tones += 1;
      const node = {
        connect: () => node,
        start: vi.fn(),
        stop: vi.fn(),
        frequency: { value: 0 },
        type: '',
      };
      return node;
    },
    createGain: () => {
      const node = {
        connect: () => node,
        gain: { setValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
      };
      return node;
    },
  };
  // A function a `new` returns the context from: the one object the module and the test both hold.
  vi.stubGlobal('AudioContext', function AudioContext() {
    return context;
  });
  return {
    context,
    made,
    become: (next: 'running' | 'suspended') => {
      act(() => {
        context.state = next;
        for (const listener of listeners) listener();
      });
    },
  };
}

beforeEach(() => {
  lockAudio();
});
afterEach(() => {
  vi.unstubAllGlobals();
  lockAudio();
});

describe('sound on load', () => {
  it('counts a context that is running at load as unlocked, and a chime plays with no tap', () => {
    const { made } = fakeContext('running');
    const { result } = renderHook(() => useIsUnlocked());
    expect(result.current).toBe(false);
    act(() => {
      watchAudio();
    });
    expect(result.current).toBe(true);
    play('chime');
    expect(made.tones).toBe(2);
  });

  it('leaves a context that is suspended at load locked, and a tap unlocks it', () => {
    const { context, made } = fakeContext('suspended');
    const { result } = renderHook(() => useIsUnlocked());
    act(() => {
      watchAudio();
    });
    expect(result.current).toBe(false);
    expect(context.resume).toHaveBeenCalled();
    play('chime');
    expect(made.tones).toBe(0);
    act(() => {
      unlockAudio();
    });
    expect(result.current).toBe(true);
    play('chime');
    expect(made.tones).toBe(2);
  });

  it('unlocks when the context starts running later, and locks again when it is suspended', () => {
    const { become } = fakeContext('suspended');
    const { result } = renderHook(() => useIsUnlocked());
    act(() => {
      watchAudio();
    });
    expect(result.current).toBe(false);
    become('running');
    expect(result.current).toBe(true);
    become('suspended');
    expect(result.current).toBe(false);
  });

  it('stays locked and quiet in a browser with no AudioContext', () => {
    vi.stubGlobal('AudioContext', undefined);
    const { result } = renderHook(() => useIsUnlocked());
    act(() => {
      watchAudio();
      unlockAudio();
    });
    expect(result.current).toBe(false);
    expect(() => {
      play('alarm');
    }).not.toThrow();
  });
});

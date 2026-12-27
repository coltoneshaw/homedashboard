import { act, fireEvent, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { holdSeconds, useHeldWhileTouched } from './useHeld';

// A test about time: fake timers move the clock by hand.

const SECOND = 1000;

const held = () =>
  renderHook(({ value }) => useHeldWhileTouched(value, value), { initialProps: { value: '9:00' } });

describe('useHeldWhileTouched', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it('follows the value while nobody touches the screen', () => {
    const { result, rerender } = held();
    rerender({ value: '9:01' });
    expect(result.current).toBe('9:01');
  });

  it.each([
    { touch: 'pointerdown', fire: () => fireEvent.pointerDown(document.body) },
    { touch: 'keydown', fire: () => fireEvent.keyDown(document.body, { key: 'a' }) },
    { touch: 'wheel', fire: () => fireEvent.wheel(document.body) },
  ])('a $touch holds the value until nobody has touched for the hold', ({ fire }) => {
    const { result, rerender } = held();
    act(() => {
      fire();
    });
    rerender({ value: '9:01' });
    expect(result.current).toBe('9:00');
    act(() => {
      vi.advanceTimersByTime((holdSeconds - 1) * SECOND);
    });
    expect(result.current).toBe('9:00');
    act(() => {
      vi.advanceTimersByTime(SECOND);
    });
    expect(result.current).toBe('9:01');
  });

  it('starts the hold again at each touch', () => {
    const { result, rerender } = held();
    act(() => {
      fireEvent.pointerDown(document.body);
    });
    act(() => {
      vi.advanceTimersByTime((holdSeconds - 1) * SECOND);
    });
    act(() => {
      fireEvent.pointerDown(document.body);
    });
    rerender({ value: '9:01' });
    act(() => {
      vi.advanceTimersByTime((holdSeconds - 1) * SECOND);
    });
    expect(result.current).toBe('9:00');
    act(() => {
      vi.advanceTimersByTime(SECOND);
    });
    expect(result.current).toBe('9:01');
  });
});

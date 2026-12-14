import { fireEvent } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  hasUnreportedActivity,
  lastActivityAt,
  markActivityReported,
  onActivity,
  resetActivity,
} from './activity';

afterEach(() => {
  vi.useRealTimers();
});

describe('activity', () => {
  it('remembers when the last input happened', () => {
    vi.useFakeTimers();
    resetActivity();
    const start = lastActivityAt();

    vi.advanceTimersByTime(30_000);
    expect(lastActivityAt()).toBe(start);

    fireEvent.keyDown(document.body, { key: 'a' });
    expect(lastActivityAt()).toBe(start + 30_000);
  });

  it('counts a tap inside a handler that stops the event', () => {
    const button = document.createElement('button');
    button.addEventListener('pointerdown', (event) => {
      event.stopPropagation();
    });
    document.body.append(button);

    expect(hasUnreportedActivity()).toBe(false);
    fireEvent.pointerDown(button);
    expect(hasUnreportedActivity()).toBe(true);
    button.remove();
  });

  it('has nothing to report once the news has been sent', () => {
    fireEvent.pointerDown(document.body);
    markActivityReported();
    expect(hasUnreportedActivity()).toBe(false);
  });

  it('calls its listeners on input until they stop listening', () => {
    const listener = vi.fn();
    const stop = onActivity(listener);
    fireEvent.pointerDown(document.body);
    expect(listener).toHaveBeenCalledTimes(1);

    stop();
    fireEvent.pointerDown(document.body);
    expect(listener).toHaveBeenCalledTimes(1);
  });
});

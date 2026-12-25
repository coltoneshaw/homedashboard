import { act, renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useGotChimes } from './got';

describe('useGotChimes', () => {
  it('shares one list: Got it in one place reaches every other', () => {
    const bell = renderHook(() => useGotChimes());
    const host = renderHook(() => useGotChimes());
    expect(host.result.current.isGot('a')).toBe(false);
    act(() => {
      bell.result.current.markGot('a');
    });
    expect(host.result.current.isGot('a')).toBe(true);
  });
});

import { afterEach, describe, expect, it, vi } from 'vitest';
import { framedParameter } from './framedParameter';

// eslint-disable-next-line unicorn/prefer-global-this -- the frame is a Window, as top is
const alone = self;

describe('framedParameter', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    history.replaceState(null, '', '/');
  });

  it.each([
    { name: 'inside a frame, a value in the address is read', isFramed: true, want: 'dark' },
    { name: 'on a screen of its own, the address is ignored', isFramed: false, want: null },
  ])('$name', ({ isFramed, want }) => {
    vi.spyOn(globalThis, 'top', 'get').mockReturnValue(isFramed ? ({} as Window) : alone);
    history.replaceState(null, '', '/?scheme=dark');
    expect(framedParameter('scheme')).toBe(want);
  });

  it('answers null for a name that is not in the address', () => {
    vi.spyOn(globalThis, 'top', 'get').mockReturnValue({} as Window);
    expect(framedParameter('trial')).toBeNull();
  });
});

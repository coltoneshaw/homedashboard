import { describe, expect, it } from 'vitest';
import { session } from '@/test/wireFixtures';
import { shouldShowParentButtons } from './useShouldShowParentButtons';

describe('who sees the parent buttons', () => {
  it.each([
    { name: 'a bare wall', given: session({ kind: 'device', canAdmin: false }), shows: true },
    {
      name: 'a locked bare wall',
      given: session({ kind: 'device', canAdmin: false, isLocked: true }),
      shows: true,
    },
    {
      name: 'a parent by PIN',
      given: session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
      shows: true,
    },
    {
      name: 'a parent by PIN on a locked screen',
      given: session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent', isLocked: true }),
      shows: true,
    },
    {
      name: 'a parent on their phone',
      given: session({ kind: 'sso', canAdmin: true, personId: 1, role: 'parent' }),
      shows: true,
    },
    {
      name: 'a kid by PIN',
      given: session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' }),
      shows: false,
    },
    {
      name: 'a kid on a locked screen',
      given: session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid', isLocked: true }),
      shows: false,
    },
    {
      name: 'a kid on their phone',
      given: session({ kind: 'sso', canAdmin: false, personId: 3, role: 'kid' }),
      shows: false,
    },
    {
      name: 'a browser nobody enrolled',
      given: session({ authenticated: false, kind: 'none', canAdmin: false }),
      shows: false,
    },
    { name: 'a service token', given: session({ kind: 'service', canAdmin: false }), shows: false },
    {
      name: 'an admin service token',
      given: session({ kind: 'service', canAdmin: true }),
      shows: false,
    },
    { name: 'no answer yet, or the session failed', given: undefined, shows: false },
  ])('$name: $shows', ({ given, shows }) => {
    expect(shouldShowParentButtons(given)).toBe(shows);
  });
});

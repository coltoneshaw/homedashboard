import { waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { useWallMark } from './useWallMark';

function Marked() {
  useWallMark();
  return null;
}

describe('useWallMark', () => {
  it.each([
    { name: 'an enrolled wall', deviceKind: 'wall' as const, isMarked: true },
    { name: 'a laptop signed in', deviceKind: 'browser' as const, isMarked: false },
  ])('$name: the page is marked wall: $isMarked', async ({ deviceKind, isMarked }) => {
    stubApi({ 'GET /session': () => session({ deviceKind }) });
    renderUi(<Marked />);
    await waitFor(() => {
      expect(document.documentElement.hasAttribute('data-wall')).toBe(isMarked);
    });
  });
});

import { act, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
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
      expect('wall' in document.documentElement.dataset).toBe(isMarked);
    });
  });

  const isMarked = () => 'wall' in document.documentElement.dataset;

  it('clears the mark when the device stops being a wall, and sets it again', async () => {
    let deviceKind: 'wall' | 'browser' = 'wall';
    stubApi({ 'GET /session': () => session({ deviceKind }) });
    const { client } = renderUi(<Marked />);
    await waitFor(() => {
      expect(isMarked()).toBe(true);
    });
    for (const [next, marked] of [
      ['browser', false],
      ['wall', true],
    ] as const) {
      deviceKind = next;
      await act(() => client.invalidateQueries({ queryKey: qk.session.all() }));
      await waitFor(() => {
        expect(isMarked()).toBe(marked);
      });
    }
  });

  it('clears the mark when the screen goes away', async () => {
    stubApi({ 'GET /session': () => session({ deviceKind: 'wall' }) });
    const { unmount } = renderUi(<Marked />);
    await waitFor(() => {
      expect(isMarked()).toBe(true);
    });
    unmount();
    expect(isMarked()).toBe(false);
  });
});

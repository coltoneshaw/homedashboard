import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ScrollPanel } from './ScrollPanel';

// The panels' observers; the test says when the end of the rows is in sight.
const watching: IntersectionObserverCallback[] = [];

class StubObserver {
  observe = vi.fn();
  disconnect = vi.fn();
  constructor(onChange: IntersectionObserverCallback) {
    watching.push(onChange);
  }
}

function seeEnd(isInSight: boolean) {
  const onChange = watching.at(-1);
  act(() => {
    onChange?.(
      [{ isIntersecting: isInSight } as IntersectionObserverEntry],
      {} as IntersectionObserver,
    );
  });
}

beforeEach(() => {
  vi.stubGlobal('IntersectionObserver', StubObserver);
});

afterEach(() => {
  vi.unstubAllGlobals();
  watching.length = 0;
});

function renderPanel() {
  renderUi(
    <ScrollPanel label="Goals">
      <p>First</p>
      <p>Last</p>
    </ScrollPanel>,
  );
  const list = screen.getByRole('region', { name: 'Goals' });
  const scrollBy = vi.fn();
  list.scrollBy = scrollBy;
  return { list, scrollBy };
}

describe('ScrollPanel', () => {
  it.each([
    { when: 'the end is out of sight', isInSight: false, hasMore: true },
    { when: 'the end is in sight', isInSight: true, hasMore: false },
  ])('shows More only while $when', ({ isInSight, hasMore }) => {
    renderPanel();
    seeEnd(isInSight);
    expect(screen.queryByRole('button', { name: 'More' }) !== null).toBe(hasMore);
  });

  it.each([
    {
      how: 'a click',
      press: (user: ReturnType<typeof userEvent.setup>) =>
        user.click(screen.getByRole('button', { name: 'More' })),
    },
    {
      how: 'Enter',
      press: async (user: ReturnType<typeof userEvent.setup>) => {
        screen.getByRole('button', { name: 'More' }).focus();
        await user.keyboard('{Enter}');
      },
    },
  ])('moves the list on with $how', async ({ press }) => {
    const user = userEvent.setup();
    const { scrollBy } = renderPanel();
    seeEnd(false);
    await press(user);
    expect(scrollBy).toHaveBeenCalledOnce();
  });

  it.each([
    { has: 'the focus', isFocused: true, lands: 'list' },
    { has: 'no focus', isFocused: false, lands: 'body' },
  ])('when More goes and it had $has, the focus is on the $lands', ({ isFocused, lands }) => {
    const { list } = renderPanel();
    seeEnd(false);
    if (isFocused) screen.getByRole('button', { name: 'More' }).focus();
    seeEnd(true);
    expect(document.activeElement).toBe(lands === 'list' ? list : document.body);
  });
});

import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { Notice, WAITING_SAYS_LOADING_MS, WAITING_SAYS_LONG_MS } from './Notice';

afterEach(() => {
  vi.useRealTimers();
});

describe('a waiting tile', () => {
  it('is quiet for a blink, then says it is loading', async () => {
    vi.useFakeTimers();
    renderUi(<Notice kind="waiting" title="Loading goals" />);
    expect(screen.queryByText('Loading')).toBeNull();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(WAITING_SAYS_LOADING_MS - 1);
    });
    expect(screen.queryByText('Loading')).toBeNull();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2);
    });
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('after a long wait says so in words and offers the way to try again', async () => {
    vi.useFakeTimers();
    renderUi(
      <Notice
        kind="waiting"
        title="Loading goals"
        action={<Button kind="quiet">Try again</Button>}
      />,
    );
    await act(async () => {
      await vi.advanceTimersByTimeAsync(WAITING_SAYS_LONG_MS - 1);
    });
    expect(screen.getByText('Loading')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2);
    });
    expect(screen.getByText('Still loading')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});

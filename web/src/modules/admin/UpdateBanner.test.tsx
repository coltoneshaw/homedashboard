import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ASKED_RETRY_WAITS, noteServerVersion, resetNewVersion } from '@/lib/newVersion';
import { checkWholeApp } from '@/lib/wholeApp';
import { renderUi } from '@/test/renderUi';
import { UpdateBanner } from './UpdateBanner';

// Whether the files came whole is wholeApp's own test; here it holds or fails.
vi.mock('@/lib/wholeApp', () => ({ checkWholeApp: vi.fn() }));
const check = vi.mocked(checkWholeApp);

beforeEach(() => {
  vi.useFakeTimers();
  resetNewVersion();
  check.mockReset();
  check.mockReturnValue(
    new Promise((resolve) => {
      setTimeout(resolve, 3_600_000, 'stalled');
    }),
  );
});

afterEach(() => {
  vi.useRealTimers();
});

function open(versions: string[]) {
  renderUi(<UpdateBanner />);
  act(() => {
    for (const v of versions) noteServerVersion(v);
  });
}

describe('the update banner', () => {
  it('shows nothing when this page is up to date', () => {
    open(['1']);
    expect(screen.queryByRole('status')).toBeNull();
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('offers Update with both versions, then says it is updating', () => {
    open(['1', '2']);
    expect(screen.getByRole('status')).toHaveTextContent('Update readyServer 2, this page 1');
    act(() => {
      screen.getByRole('button', { name: 'Update' }).click();
    });
    expect(screen.getByRole('status')).toHaveTextContent('Updating');
  });

  it('says the update failed, why, that this page keeps working, and offers Try again', async () => {
    check.mockResolvedValue('broken');
    open(['1', '2']);
    act(() => {
      screen.getByRole('button', { name: 'Update' }).click();
    });
    for (const gap of [0, ...ASKED_RETRY_WAITS]) {
      await act(async () => {
        await vi.advanceTimersByTimeAsync(gap);
      });
    }
    expect(screen.getByRole('alert')).toHaveTextContent(
      'Update failedA file came down incomplete.Still working on 1.',
    );
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});

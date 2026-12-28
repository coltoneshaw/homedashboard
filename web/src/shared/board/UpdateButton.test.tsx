import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  ASKED_RETRY_WAITS,
  noteServerVersion,
  resetNewVersion,
  updateNow,
  useReloadOnNewVersion,
} from '@/lib/newVersion';
import { checkWholeApp } from '@/lib/wholeApp';
import { renderUi } from '@/test/renderUi';
import { UpdateButton } from './UpdateButton';

vi.mock('@/lib/wholeApp', () => ({ checkWholeApp: vi.fn() }));
const check = vi.mocked(checkWholeApp);

function Header() {
  useReloadOnNewVersion();
  return <UpdateButton />;
}

beforeEach(() => {
  vi.useFakeTimers();
  resetNewVersion();
  check.mockReset();
  check.mockResolvedValue('unreachable');
});

afterEach(() => {
  vi.useRealTimers();
});

describe('the header Update button', () => {
  it('stays one button saying Update failed, with why as its description and in what it opens', async () => {
    renderUi(<Header />);
    act(() => {
      noteServerVersion('1');
      noteServerVersion('2');
    });
    // Waited over a minute: the button shows.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(70_000);
    });
    act(() => {
      updateNow();
    });
    for (const gap of [0, ...ASKED_RETRY_WAITS]) {
      await act(async () => {
        await vi.advanceTimersByTimeAsync(gap);
      });
    }
    const failed = screen.getByRole('button', { name: 'Update failed' });
    expect(failed).toHaveAccessibleDescription('The server could not be reached.');
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
    await act(async () => {
      failed.click();
      await vi.advanceTimersByTimeAsync(500);
    });
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
    expect(screen.getByText('Still working on 1.')).toBeVisible();
  });
});

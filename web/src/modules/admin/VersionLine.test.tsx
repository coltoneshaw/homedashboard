import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ASKED_RETRY_WAITS, noteServerVersion, resetNewVersion } from '@/lib/newVersion';
import { checkWholeApp } from '@/lib/wholeApp';
import { renderUi } from '@/test/renderUi';
import { VersionLine } from './VersionLine';

// Whether the files came whole is wholeApp's own test; here it says ready
// unless a test says otherwise.
vi.mock('@/lib/wholeApp', () => ({ checkWholeApp: vi.fn() }));
const check = vi.mocked(checkWholeApp);

beforeEach(() => {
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

describe('the version line', () => {
  it.each([
    {
      name: 'up to date',
      versions: ['1'],
      server: 'Server 1',
      page: 'This page 1',
      hasUpdate: false,
    },
    {
      name: 'behind',
      versions: ['1', '2'],
      server: 'Server 2',
      page: 'This page 1',
      hasUpdate: true,
    },
  ])('$name', ({ versions, server, page, hasUpdate }) => {
    renderUi(<VersionLine />);
    act(() => {
      for (const v of versions) noteServerVersion(v);
    });
    expect(screen.getByText(server)).toBeVisible();
    expect(screen.getByText(page)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Update' }) !== null).toBe(hasUpdate);
  });

  it('says it is getting the update when tapped before the new version is ready', () => {
    renderUi(<VersionLine />);
    act(() => {
      noteServerVersion('1');
      noteServerVersion('2');
    });
    act(() => {
      screen.getByRole('button', { name: 'Update' }).click();
    });
    expect(screen.getByRole('button', { name: 'Getting the update' })).toBeVisible();
  });

  it('says the update failed, why, that this page keeps working, and offers Try again', async () => {
    vi.useFakeTimers();
    check.mockResolvedValue('stalled');
    renderUi(<VersionLine />);
    act(() => {
      noteServerVersion('1');
      noteServerVersion('2');
    });
    act(() => {
      screen.getByRole('button', { name: 'Update' }).click();
    });
    for (const gap of [0, ...ASKED_RETRY_WAITS]) {
      await act(async () => {
        await vi.advanceTimersByTimeAsync(gap);
      });
    }
    expect(screen.getByRole('status')).toHaveTextContent(
      'Update failedThe connection stopped sending.Still working on 1.',
    );
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('says nothing before the server has', () => {
    renderUi(<VersionLine />);
    expect(screen.queryByText(/^Server/)).toBeNull();
  });
});

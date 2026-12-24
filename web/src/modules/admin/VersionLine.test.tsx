import { act, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { noteServerVersion, resetNewVersion } from '@/lib/newVersion';
import { renderUi } from '@/test/renderUi';
import { VersionLine } from './VersionLine';

beforeEach(() => {
  resetNewVersion();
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

  it('says the update failed and offers Try again when the new version does not come down', async () => {
    // No server in this test: the try for the new version fails.
    renderUi(<VersionLine />);
    act(() => {
      noteServerVersion('1');
      noteServerVersion('2');
    });
    act(() => {
      screen.getByRole('button', { name: 'Update' }).click();
    });
    expect(await screen.findByText('Update failed')).toBeVisible();
    expect(screen.getByRole('status')).toHaveTextContent('Update failed');
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('says nothing before the server has', () => {
    renderUi(<VersionLine />);
    expect(screen.queryByText(/^Server/)).toBeNull();
  });
});

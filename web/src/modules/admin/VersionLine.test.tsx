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
    { name: 'up to date', versions: ['1'], server: 'Server 1', page: 'This page 1' },
    { name: 'behind', versions: ['1', '2'], server: 'Server 2', page: 'This page 1' },
  ])('$name, quietly and with no button', ({ versions, server, page }) => {
    renderUi(<VersionLine />);
    act(() => {
      for (const v of versions) noteServerVersion(v);
    });
    expect(screen.getByText(server)).toBeVisible();
    expect(screen.getByText(page)).toBeVisible();
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('says nothing before the server has', () => {
    renderUi(<VersionLine />);
    expect(screen.queryByText(/^Server/)).toBeNull();
  });
});

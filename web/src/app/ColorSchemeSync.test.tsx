import { waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ColorSchemeSync } from './ColorSchemeSync';

describe('ColorSchemeSync', () => {
  it.each(['dark', 'light'] as const)(
    "puts Mantine on the device's %s scheme, so Admin follows the wall",
    async (colorScheme) => {
      renderUi(<ColorSchemeSync />, { theme: 'admin', session: { colorScheme } });
      await waitFor(() => {
        expect(document.documentElement).toHaveAttribute('data-mantine-color-scheme', colorScheme);
      });
    },
  );
});

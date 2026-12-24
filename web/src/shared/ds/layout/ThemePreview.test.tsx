import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { presets } from '../theme/presets';
import { ThemePreview } from './ThemePreview';

describe('ThemePreview', () => {
  it.each(['light', 'dark'] as const)(
    'draws the greeting of a preset with a banner in %s',
    async (scheme) => {
      const christmas = presets[1];
      if (!christmas) throw new Error('no second preset');
      const { container } = renderUi(<ThemePreview preset={christmas} scheme={scheme} />);
      // A picture of the wall, so it is hidden from controls and focus.
      const box = container.querySelector('[data-theme-preview]');
      expect(box).toHaveAttribute('aria-hidden');
      expect(await screen.findByText('Merry Christmas')).toBeInTheDocument();
    },
  );
});

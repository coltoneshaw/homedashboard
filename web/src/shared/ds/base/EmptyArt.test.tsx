import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { EmptyArt } from './EmptyArt';

describe('EmptyArt', () => {
  it.each([{ of: 'plate' as const }, { of: 'wobble' as const }, { of: 'face' as const }, { of: 'cloche' as const }])(
    'draws the $of as decoration a screen reader skips',
    ({ of }) => {
      const { container } = renderUi(<EmptyArt of={of} />);
      const art = container.querySelector('svg');
      expect(art).not.toBeNull();
      expect(art).toHaveAttribute('aria-hidden', 'true');
      expect(art?.querySelectorAll('path, rect, circle').length).toBeGreaterThan(1);
    },
  );
});

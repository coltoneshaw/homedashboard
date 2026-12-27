import { fireEvent, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Tile } from './Tile';

// The tile's own panel: the element that carries the picture variable.
function pictured(container: HTMLElement): HTMLElement | null {
  return container.querySelector<HTMLElement>('[style*="--tile-picture"]');
}

describe('a tile with a picture', () => {
  it('fills with the picture and keeps its words', () => {
    const { container } = renderUi(
      <Tile label="Family movie night" picture="/poster.jpg">
        <p>The Night Kite</p>
      </Tile>,
    );
    expect(pictured(container)?.style.getPropertyValue('--tile-picture')).toBe(
      'url("/poster.jpg")',
    );
    expect(screen.getByText('The Night Kite')).toBeInTheDocument();
  });

  it('falls back to its tone when the picture does not load', () => {
    const { container } = renderUi(
      <Tile label="Family movie night" tone="sun" picture="/missing.jpg">
        <p>The Night Kite</p>
      </Tile>,
    );
    const probe = container.querySelector('img[hidden]');
    expect(probe).not.toBeNull();
    if (probe) fireEvent.error(probe);
    expect(pictured(container)).toBeNull();
    expect(screen.getByText('The Night Kite')).toBeInTheDocument();
  });
});

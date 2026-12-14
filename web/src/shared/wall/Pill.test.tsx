import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { haley } from '@/test/fixtures';
import { renderUi } from '@/test/renderUi';
import { Icon } from './Icon';
import { Pill } from './Pill';

describe('Pill', () => {
  it('shows its text', () => {
    renderUi(
      <Pill tone="accent" size="md">
        Weekly
      </Pill>,
    );
    expect(screen.getByText('Weekly')).toBeInTheDocument();
  });

  it("takes a person's colour and an icon", () => {
    const { container } = renderUi(
      <Pill tone="person" size="lg" personColor={haley.color} icon={<Icon name="lock" size={20} />}>
        Just for Haley
      </Pill>,
    );
    expect(screen.getByText('Just for Haley').style.getPropertyValue('--person')).toBe(haley.color);
    expect(container.querySelector('[data-icon="lock"]')).toBeInTheDocument();
  });

  it.each(['surface', 'accent', 'dark', 'coral', 'lane', 'person'] as const)(
    'has a %s tone',
    (tone) => {
      renderUi(
        <Pill tone={tone} size="sm">
          Tag
        </Pill>,
      );
      expect(screen.getByText('Tag')).toBeInTheDocument();
    },
  );
});

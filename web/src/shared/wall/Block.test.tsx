import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { philip } from '@/test/fixtures';
import { renderUi } from '@/test/renderUi';
import { Block } from './Block';

describe('Block', () => {
  it('shows what is inside it', () => {
    renderUi(<Block fill="surface">Everyone's day</Block>);
    expect(screen.getByText("Everyone's day")).toBeInTheDocument();
  });

  it('can be a landmark of its own', () => {
    renderUi(
      <Block fill="accent" as="aside">
        Dinner tonight
      </Block>,
    );
    expect(screen.getByRole('complementary')).toHaveTextContent('Dinner tonight');
  });

  it("carries a person's colour, its padding and the screen's own class", () => {
    renderUi(
      <Block fill="person" personColor={philip.color} pad={18} className="card">
        Philip
      </Block>,
    );
    const block = screen.getByText('Philip');
    expect(block.style.getPropertyValue('--person')).toBe(philip.color);
    expect(block.style.getPropertyValue('--block-pad')).toBe('18');
    expect(block).toHaveClass('card');
  });
});

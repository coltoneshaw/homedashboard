import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Star } from './Star';

describe('Star', () => {
  it('is a solid star when dark, hidden from screen readers', () => {
    const { container } = renderUi(<Star size={84} fill="dark" />);
    const star = container.querySelector('[data-star]');
    expect(star).toHaveAttribute('data-star', 'solid');
    expect(star).toHaveAttribute('aria-hidden', 'true');
    expect(star?.childElementCount).toBe(0);
    expect((star as HTMLElement).style.getPropertyValue('--star')).toBe('84');
  });

  it("is an outlined star filled with a person's colour", () => {
    const { container } = renderUi(<Star size={96} fill="#cbb8ff" />);
    const star = container.querySelector<HTMLElement>('[data-star]');
    expect(star).toHaveAttribute('data-star', 'outlined');
    expect(star?.style.getPropertyValue('--star-fill')).toBe('#cbb8ff');
    expect(star?.childElementCount).toBe(1);
  });

  it.each([
    ['surface', 'var(--hd-surface)'],
    ['accent', 'var(--hd-accent)'],
  ])('fills with the %s token', (fill, value) => {
    const { container } = renderUi(<Star size={96} fill={fill} />);
    expect(
      container.querySelector<HTMLElement>('[data-star]')?.style.getPropertyValue('--star-fill'),
    ).toBe(value);
  });
});

import { describe, expect, it } from 'vitest';
import { seedPeople } from '@/test/fixtures';
import { renderUi } from '@/test/renderUi';
import { PersonDots } from './PersonDots';

describe('PersonDots', () => {
  it('draws one dot per colour, in order, hidden from screen readers', () => {
    const colors = seedPeople.map((person) => person.color);
    const { container } = renderUi(<PersonDots colors={colors} />);
    const dots = container.querySelector('[aria-hidden="true"]');
    expect(dots?.children).toHaveLength(4);
    expect([...(dots?.children ?? [])].map((dot) => (dot as HTMLElement).style.background)).toEqual(
      ['rgb(158, 201, 255)', 'rgb(255, 179, 212)', 'rgb(155, 231, 184)', 'rgb(203, 184, 255)'],
    );
  });

  it('adds a dot for the whole family', () => {
    const { container } = renderUi(<PersonDots colors={['#9ec9ff']} family size={12} />);
    expect(container.querySelector('[aria-hidden="true"]')?.children).toHaveLength(2);
  });
});

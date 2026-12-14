import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Icon } from './Icon';
import { iconShapes } from './iconPaths';

describe('Icon', () => {
  it('draws every icon the wall has, hidden from screen readers', () => {
    const names = Object.keys(iconShapes) as (keyof typeof iconShapes)[];
    expect(names).toEqual([
      'today',
      'calendar',
      'chores',
      'meals',
      'goals',
      'house',
      'movies',
      'money',
      'lock',
      'mic',
      'speak',
      'back',
      'plus',
      'check',
    ]);
    const { container } = renderUi(
      <>
        {names.map((name) => (
          <Icon key={name} name={name} />
        ))}
      </>,
    );
    const drawn = [...container.querySelectorAll<SVGElement>('[data-icon]')];
    expect(drawn.map((icon) => icon.dataset['icon'])).toEqual(names);
    for (const icon of drawn) {
      expect(icon).toHaveAttribute('aria-hidden', 'true');
      expect(icon.childElementCount).toBeGreaterThan(0);
    }
  });

  it('is sized in design pixels', () => {
    const { container } = renderUi(<Icon name="mic" size={48} />);
    // One design pixel is one CSS pixel on the canvas.
    expect(container.querySelector('[data-icon="mic"]')).toHaveStyle({
      width: '48px',
      height: '48px',
    });
  });
});

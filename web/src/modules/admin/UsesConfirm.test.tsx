import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import type { Uses } from '@/lib/wire';
import { goalUse, uses } from '@/test/wireFixtures';
import { UsesConfirm } from './UsesConfirm';
import { isUsed, mergeUses, usesLine } from './uses';

const goal = (id: number) => goalUse({ id, title: `Goal ${String(id)}` });
const goals = (count: number) => Array.from({ length: count }, (_, index) => goal(index + 1));

describe('usesLine', () => {
  it.each<[string, Uses, string]>([
    ['nothing', uses(), ''],
    ['one goal', uses({ goals: goals(1) }), '1 goal uses this'],
    ['one tile', uses({ tiles: 1 }), '1 tile uses this'],
    ['both', uses({ goals: goals(3), tiles: 2 }), '3 goals and 2 tiles use this'],
    ['a hidden goal counts', uses({ goals: goals(1), hiddenGoals: 1 }), '2 goals use this'],
    ['only hidden goals', uses({ hiddenGoals: 1 }), '1 goal uses this'],
  ])('%s', (_, uses, line) => {
    expect(usesLine(uses)).toBe(line);
    expect(isUsed(uses)).toBe(line !== '');
  });
});

describe('UsesConfirm', () => {
  const show = (uses: Uses, effect: 'off' | 'hide') => {
    renderUi(
      <UsesConfirm
        opened
        title="Switch off Money?"
        uses={uses}
        effect={effect}
        confirmLabel="Switch off"
        onConfirm={vi.fn()}
        onClose={vi.fn()}
      />,
    );
  };

  it('names five goals, then counts the rest with the hidden ones', () => {
    show(uses({ goals: goals(7), hiddenGoals: 1, tiles: 2 }), 'off');
    const list = screen.getByRole('list', { name: 'Goals' });
    expect(list.querySelectorAll('li')).toHaveLength(6);
    expect(screen.getByText('Goal 5')).toBeInTheDocument();
    expect(screen.queryByText('Goal 6')).not.toBeInTheDocument();
    expect(screen.getByText('and 3 more')).toBeInTheDocument();
    expect(screen.getByText('8 goals and 2 tiles use this')).toBeInTheDocument();
  });

  it.each<[string, Uses, 'off' | 'hide', string | undefined]>([
    [
      'a module off pauses goals',
      uses({ goals: goals(1) }),
      'off',
      'Goals pause. Tiles keep their place and say it is off.',
    ],
    [
      'a module off with tiles only says so too',
      uses({ tiles: 2 }),
      'off',
      'Goals pause. Tiles keep their place and say it is off.',
    ],
    [
      'a thing hidden keeps its one goal',
      uses({ goals: goals(1) }),
      'hide',
      'This goal still uses it and still shows to whoever it is shared with.',
    ],
    [
      'a thing hidden keeps its goals',
      uses({ goals: goals(1), hiddenGoals: 1 }),
      'hide',
      'These goals still use it and still show to whoever they are shared with.',
    ],
    ['a thing hidden with tiles only says nothing of goals', uses({ tiles: 1 }), 'hide', undefined],
  ])('%s', (_, uses, effect, words) => {
    show(uses, effect);
    expect(screen.getByRole('button', { name: 'Switch off' })).toBeInTheDocument();
    if (words === undefined) {
      expect(screen.queryByText(/goals/)).not.toBeInTheDocument();
    } else {
      expect(screen.getByText(words)).toBeInTheDocument();
    }
  });
});

describe('mergeUses', () => {
  it('names each goal once and adds the hidden and the tiles', () => {
    const first = uses({ goals: [goal(1), goal(2)], hiddenGoals: 1, tiles: 2 });
    const second = uses({ goals: [goal(2), goal(3)], tiles: 1 });
    const both = uses({ goals: [goal(1), goal(2), goal(3)], hiddenGoals: 1, tiles: 3 });
    expect(mergeUses([first, second])).toEqual(both);
  });
});

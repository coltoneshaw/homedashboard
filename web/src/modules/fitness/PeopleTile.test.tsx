import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { TileSize } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { fitnessWeek } from './fitnessFixtures';
import { PeopleTile } from './FitnessTiles';

describe('PeopleTile for a reader sent nobody', () => {
  it.each<{ size: TileSize; isHeaded: boolean }>([
    { size: '6x2', isHeaded: true },
    { size: '2x1', isHeaded: false },
  ])('at $size says whose screen this is: $isHeaded', async ({ size, isHeaded }) => {
    stubApi({
      'GET /people': () => personList(),
      'GET /fitness/week': () => fitnessWeek({ people: [], isKept: true }),
    });
    renderUi(<PeopleTile settings={{}} size={size} />);
    expect(await screen.findByRole('button', { name: 'More for parents · PIN' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Fitness is for the parents' }) !== null).toBe(
      isHeaded,
    );
  });
});

import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { goalList } from '@/test/wireFixtures';
import { KeptTile } from './KeptTile';

describe('KeptTile', () => {
  it.each([
    { name: 'something was left out', isMore: true, shown: true },
    { name: 'nothing was left out', isMore: false, shown: false },
  ])('$name', async ({ isMore, shown }) => {
    let hasAsked = false;
    stubApi({
      'GET /goals': () => {
        hasAsked = true;
        return goalList({ goals: [], isMoreForParents: isMore });
      },
    });
    renderUi(<KeptTile />);
    if (shown) {
      expect(await screen.findByRole('button', { name: /More for parents/ })).toBeVisible();
    } else {
      await waitFor(() => {
        expect(hasAsked).toBe(true);
      });
      expect(screen.queryByRole('button', { name: /More for parents/ })).toBeNull();
    }
  });
});

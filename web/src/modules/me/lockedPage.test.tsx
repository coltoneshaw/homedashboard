import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { board } from '@/test/wireFixtures';
import { meModule } from './module';

// The seed family is Alex 1 and Jo 2, the parents, and Fi 3 and Wren 4, the kids.
const FI = 3;
const LOCKED = 'Locked by a parent';

describe('a person page a parent has locked', () => {
  it.each([
    {
      name: "the kid's own locked page says why, and has no Arrange",
      who: 'kid',
      personId: FI,
      isLocked: true,
      canArrange: false,
      sees: LOCKED,
    },
    {
      name: "the kid's own page, unlocked, has Arrange and no line",
      who: 'kid',
      personId: FI,
      isLocked: false,
      canArrange: true,
      sees: 'Arrange',
    },
    {
      name: 'a parent on the locked page still has Arrange and no line',
      who: 'parent',
      personId: 1,
      isLocked: true,
      canArrange: true,
      sees: 'Arrange',
    },
  ] as const)('$name', async ({ who, personId, isLocked, canArrange, sees }) => {
    renderModule(meModule, {
      at: `/me/${String(FI)}`,
      who,
      personId,
      api: {
        'GET /boards/{key}': ({ path }) => board({ key: path['key'] ?? '', isLocked, canArrange }),
      },
    });
    if (sees === LOCKED) {
      expect(await screen.findByText(LOCKED)).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Arrange' })).toBeNull();
      return;
    }
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(screen.queryByText(LOCKED)).toBeNull();
  });

  it('says nothing about a lock before the server has answered', async () => {
    renderModule(meModule, { at: `/me/${String(FI)}`, who: 'kid', personId: FI });
    await waitFor(() => {
      expect(screen.queryByText(LOCKED)).toBeNull();
    });
  });
});

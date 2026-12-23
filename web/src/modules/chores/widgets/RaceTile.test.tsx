import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { chorePerson, choresBoard } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { choresModule } from '../module';

// In the seed family Jo is 2, Fi is 3 and Wren is 4; the household hides Wren from the race.
function show(size: TileSize, api: ReturnType<typeof choresStubs>) {
  function Harness() {
    return (
      <BoardPage
        board="tilehost"
        title="Host"
        defaults={[{ id: 'chores.race', widget: 'chores.race', size }]}
      />
    );
  }
  const host = defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
  return renderModule(host, { at: '/host', beside: [choresModule], api });
}

describe('RaceTile', () => {
  it.each([
    ['1x1' as const, 'Jo and Fi tie', 'This week'],
    ['2x1' as const, 'Jo', 'Resets Monday'],
    ['4x1' as const, /Spending stars does not lower a place/, 'Resets Monday'],
  ])('draws the race at %s', async (size, words, hint) => {
    show(size, choresStubs());
    expect(await screen.findByText('Star race')).toBeVisible();
    expect(await screen.findAllByText(words)).not.toHaveLength(0);
    expect(screen.getByText(hint)).toBeVisible();
  });

  it('draws only the people the server sent stars for', async () => {
    show('2x1', choresStubs());
    expect(await screen.findByLabelText('Jo: 6 stars')).toBeVisible();
    expect(screen.getByLabelText('Fi: 6 stars')).toBeVisible();
    expect(screen.queryByText('Wren')).toBeNull();
  });

  it('names the leader and the gap', async () => {
    show('1x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({ personId: 2, starsThisWeek: 9, starsLastWeek: 7, place: 1 }),
            chorePerson({ personId: 3, starsThisWeek: 8, starsLastWeek: 9, place: 2 }),
          ],
        }),
    });
    expect(await screen.findByText('Jo leads by 1')).toBeVisible();
    expect(screen.getByText('+2 on last week')).toBeVisible();
  });

  it('says so when nobody has stars', async () => {
    show('2x1', {
      ...choresStubs(),
      'GET /chores': () => choresBoard({ people: [chorePerson({ personId: 2 })] }),
    });
    expect(await screen.findByText('No stars yet')).toBeVisible();
  });

  it('says so when the race cannot be read', async () => {
    show('2x1', { ...choresStubs(), 'GET /chores': () => refuse(500, 'Down') });
    expect(await screen.findByText('Could not load the race')).toBeVisible();
  });
});

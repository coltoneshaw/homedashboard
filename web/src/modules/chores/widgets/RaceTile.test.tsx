import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import type { ChorePerson } from '@/lib/wire';
import { choreAhead, chorePerson, choresBoard, without } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { choresModule } from '../module';

// In the seed family Jo is 2, Fi is 3 and Wren is 4; the household hides Wren from the race.
function show(size: TileSize, api: ReturnType<typeof choresStubs>, who?: 'kid') {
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
  return renderModule(host, {
    at: '/host',
    beside: [choresModule],
    api,
    ...(who && { who }),
  });
}

/**
A person with no stars yet, as the server sends them: no place.
*/
const start = (personId: number): ChorePerson =>
  without(chorePerson({ personId }), 'place', 'placeLastWeek', 'weeks');

afterEach(() => {
  vi.restoreAllMocks();
});

describe('RaceTile', () => {
  // Whole rows only: with room for one row and the line, the rest go to "+N more".
  it('keeps whole rows at 1x1 and says how many it left out', async () => {
    fitLayout(fitRow + fitGap + fitLine);
    show('1x1', choresStubs());
    const rows = await screen.findByRole('list', { name: 'The rest of the race' });
    expect(rows.children).toHaveLength(1);
  });

  // A family tile never hides a person: at 2x1 every one is there, even short of room.
  it('shows every person at 2x1', async () => {
    fitLayout(fitRow + fitGap + fitLine);
    show('2x1', choresStubs());
    const rows = await screen.findByRole('list', { name: 'Places' });
    expect(rows.children.length).toBeGreaterThan(1);
    expect(screen.queryByText(/^\+\d+ more$/)).not.toBeInTheDocument();
  });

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

  // A kid's reader is sent stars and no place: the race is then a list of stars, not a ranking.
  it.each([
    { size: '1x1' as const, shown: '8 ★' },
    { size: '2x1' as const, shown: '8 ★' },
    { size: '4x1' as const, shown: '8 ★' },
  ])('draws stars and no place when the server sends none, at $size', async ({ size, shown }) => {
    show(size, {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            { ...start(2), starsThisWeek: 9 },
            { ...start(3), starsThisWeek: 8 },
          ],
        }),
    });
    expect(await screen.findByText(shown)).toBeVisible();
    expect(screen.getByText('9 ★')).toBeVisible();
    expect(screen.queryByText('No stars yet')).toBeNull();
    expect(screen.queryByText(/leads|tie/)).toBeNull();
    expect(screen.queryByText(/does not lower a place/)).toBeNull();
    expect(screen.queryByRole('img', { name: /^\d+(st|nd|rd|th)$/ })).toBeNull();
  });

  it('keeps the order sent when no place is sent, and never orders by stars', async () => {
    show('2x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            { ...start(3), starsThisWeek: 2 },
            { ...start(2), starsThisWeek: 9 },
          ],
        }),
    });
    const rows = await screen.findByRole('list', { name: 'Places' });
    expect(rows.textContent).toMatch(/Fi.*2 ★.*Jo.*9 ★/);
  });

  it('names the leader and the gap', async () => {
    show('1x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({
              personId: 2,
              starsThisWeek: 9,
              starsLastWeek: 7,
              starsChange: 2,
              place: 1,
            }),
            chorePerson({
              personId: 3,
              starsThisWeek: 8,
              starsLastWeek: 9,
              place: 2,
              behindNext: choreAhead({ personId: 2, stars: 1 }),
            }),
          ],
        }),
    });
    expect(await screen.findByText('Jo leads by 1')).toBeVisible();
    expect(screen.getByText('+2 on last week')).toBeVisible();
  });

  it.each([
    ['sent', { starsChange: 2 }, '+2 on last week'],
    ['sent as zero', { starsChange: 0 }, 'Same as last week'],
    ['sent as a drop', { starsChange: -3 }, '-3 on last week'],
  ])('says the change on last week as the server counts it: %s', async (_name, sent, words) => {
    show('1x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [chorePerson({ personId: 2, starsThisWeek: 9, place: 1, ...sent })],
        }),
    });
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('says only who leads when the server sends no gap', async () => {
    show('1x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({ personId: 2, starsThisWeek: 9, place: 1 }),
            chorePerson({ personId: 3, starsThisWeek: 8, place: 2 }),
          ],
        }),
    });
    expect(await screen.findByText('Jo leads')).toBeVisible();
  });

  it('draws no change line and no gap line when the server sends neither', async () => {
    show('4x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({ personId: 2, starsThisWeek: 9, starsLastWeek: 7, place: 1 }),
            chorePerson({ personId: 3, starsThisWeek: 8, starsLastWeek: 9, place: 2 }),
          ],
        }),
    });
    expect(await screen.findByLabelText('Jo: 9 stars')).toBeVisible();
    expect(screen.queryByText(/on last week/)).toBeNull();
    expect(screen.queryByText(/behind/)).toBeNull();
  });

  it('says how far behind the person above a row is, from behindNext', async () => {
    show('4x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({ personId: 2, starsThisWeek: 9, place: 1 }),
            chorePerson({
              personId: 3,
              starsThisWeek: 8,
              place: 2,
              behindNext: choreAhead({ personId: 2, stars: 1 }),
            }),
          ],
        }),
    });
    expect(await screen.findByText('1 behind Jo')).toBeVisible();
  });

  it.each([
    ['1x1' as const, ['No stars yet']],
    ['2x1' as const, []],
  ])('draws the people at 0 when nobody has stars yet, at %s', async (size, words) => {
    show(size, {
      ...choresStubs(),
      'GET /chores': () => choresBoard({ people: [start(3), start(2)] }),
    });
    expect(await screen.findByText('Jo')).toBeVisible();
    for (const word of words) expect(screen.getByText(word)).toBeVisible();
    expect(screen.getByText('Fi')).toBeVisible();
  });

  it('keeps the words when the server sends no people', async () => {
    show('2x1', { ...choresStubs(), 'GET /chores': () => choresBoard({ people: [] }) });
    expect(await screen.findByText('No stars yet')).toBeVisible();
  });

  it('draws the same race to a kid', async () => {
    show('2x1', choresStubs(), 'kid');
    expect(await screen.findByLabelText('Jo: 6 stars')).toBeVisible();
    expect(screen.getByLabelText('Fi: 6 stars')).toBeVisible();
    expect(screen.queryByText('Wren')).toBeNull();
  });

  it('draws three of four people with no hint of the fourth', async () => {
    show('4x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          isMoreForParents: false,
          people: [
            chorePerson({ personId: 1, starsThisWeek: 5, place: 1 }),
            chorePerson({ personId: 2, starsThisWeek: 3, place: 2 }),
            chorePerson({ personId: 3, starsThisWeek: 1, place: 3 }),
          ],
        }),
    });
    expect(await screen.findAllByRole('img', { name: /stars$/ })).toHaveLength(3);
    expect(screen.queryByText('Wren')).toBeNull();
    expect(screen.queryByText(/more for/i)).toBeNull();
    expect(screen.queryByText(/leads by/)).toBeNull();
  });

  it('orders by the server place only and keeps ties in the order sent', async () => {
    // Fi (3) is sent before Jo (2), so the order sent cannot be told from the order of ids.
    show('2x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({ personId: 3, starsThisWeek: 6, place: 1 }),
            chorePerson({ personId: 2, starsThisWeek: 6, place: 1 }),
          ],
        }),
    });
    expect(await screen.findAllByLabelText(/: 6 stars$/)).toHaveLength(2);
    const names = screen
      .getAllByLabelText(/: 6 stars$/)
      .map((one) => one.getAttribute('aria-label'));
    expect(names).toEqual(['Fi: 6 stars', 'Jo: 6 stars']);
    expect(screen.getAllByLabelText('1st')).toHaveLength(2);
  });

  it("takes the gap from the second place's behindNext, not from the stars", async () => {
    show('1x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({ personId: 1, starsThisWeek: 7, place: 3 }),
            chorePerson({ personId: 2, starsThisWeek: 9, place: 1 }),
            chorePerson({
              personId: 3,
              starsThisWeek: 8,
              place: 2,
              behindNext: choreAhead({ personId: 2, stars: 4 }),
            }),
          ],
        }),
    });
    expect(await screen.findByText('Jo leads by 4')).toBeVisible();
    expect(screen.queryByText('Jo leads by 1')).toBeNull();
  });

  it('says when the week resets from the week start', async () => {
    show('2x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          weekStart: '2026-12-20',
          people: [chorePerson({ personId: 2, starsThisWeek: 2, place: 1 })],
        }),
    });
    expect(await screen.findByText('Resets Sunday')).toBeVisible();
  });

  it('says so when the race cannot be read', async () => {
    show('2x1', { ...choresStubs(), 'GET /chores': () => refuse(500, 'Down') });
    expect(await screen.findByText('Could not load the race')).toBeVisible();
  });

  // The closing line names last week's winner only when the server sent one.
  it.each([
    { name: 'places and no winner', placed: true, line: 'Spending stars does not lower a place.' },
    { name: 'no places and no winner', placed: false, line: null },
  ])('draws the closing line for $name at 4x1', async ({ placed, line }) => {
    show('4x1', {
      ...choresStubs(),
      'GET /chores': () =>
        choresBoard({
          people: [
            { ...start(2), starsThisWeek: 9, ...(placed && { place: 1 }) },
            { ...start(3), starsThisWeek: 8, ...(placed && { place: 2 }) },
          ],
        }),
    });
    expect(await screen.findByText('9 ★')).toBeVisible();
    expect(screen.queryByText(/Last week .* won/)).toBeNull();
    if (line) expect(screen.getByText(line)).toBeVisible();
    else expect(screen.queryByText(/does not lower a place/)).toBeNull();
  });

  // With no places sent, the person looking leads, so a short tile still shows their stars.
  it.each([
    { name: 'a kid leads their own race', who: 'kid' as const, first: /Fi.*2 ★.*Jo.*9 ★/ },
    { name: 'a bare wall keeps the family order', who: undefined, first: /Jo.*9 ★.*Fi.*2 ★/ },
  ])('$name', async ({ who, first }) => {
    show(
      '2x1',
      {
        ...choresStubs(),
        'GET /chores': () =>
          choresBoard({
            people: [
              { ...start(2), starsThisWeek: 9 },
              { ...start(3), starsThisWeek: 2 },
            ],
          }),
      },
      who,
    );
    const rows = await screen.findByRole('list', { name: 'Places' });
    expect(rows.textContent).toMatch(first);
  });
});

import { screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { person, personList } from '@/test/wireFixtures';
import { WeekTile } from './WeekTile';

/**
The people the household's chores belong to: Alex 2, Jo 3 and Fi 4.
*/
const family = () =>
  personList({
    people: [
      person({ id: 2, name: 'Alex' }),
      person({ id: 3, name: 'Jo', color: '#ffb3d4', sortOrder: 2 }),
      person({
        id: 4,
        name: 'Fi',
        color: '#9be7b8',
        role: 'kid',
        sortOrder: 3,
      }),
    ],
  });

afterEach(() => {
  vi.restoreAllMocks();
});

describe('WeekTile', () => {
  it.each([
    ['no date asks for this week', undefined, null],
    ['an empty date asks for this week', { date: '' }, null],
    ['a date asks for that week', { date: '2027-01-03' }, '2027-01-03'],
  ])('%s', async (_name, settings, want) => {
    const asked: (string | null)[] = [];
    const board = choresStubs()['GET /chores'];
    stubApi({
      ...choresStubs(),
      'GET /people': family,
      'GET /chores': (request) => {
        asked.push(request.query.get('date'));
        if (!board) throw new Error('no chores board stub');
        return board(request);
      },
    });
    renderUi(<WeekTile size="2x1" settings={settings} />);
    expect(await screen.findByText('Jobs this week')).toBeVisible();
    expect(asked.at(-1)).toBe(want);
  });

  it('keeps whole rows at 2x1 and says how many people it left out', async () => {
    fitLayout(fitRow + fitGap + fitLine);
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<WeekTile size="2x1" />);
    // The rows are fitted once the server has named the people.
    expect(await screen.findByRole('button', { name: 'Show all 3 people' })).toBeVisible();
    const rows = screen.getByRole('list', { name: "Each person's jobs" });
    expect(rows.children).toHaveLength(1);
  });

  it.each([
    ['1x1' as const, '7 of 9', ['Most left: Alex, 2']],
    ['2x1' as const, '3 of 3', []],
    ['2x2' as const, '7 of 9', ['done so far']],
  ])('draws the week at %s', async (size, count, words) => {
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<WeekTile size={size} />);
    expect(await screen.findByText('Jobs this week')).toBeVisible();
    expect(await screen.findAllByText(new RegExp(count))).not.toHaveLength(0);
    for (const word of words) expect(screen.getByText(word)).toBeVisible();
  });

  // 2x2 is the family's count, then one row of days a person.
  it('draws a row of days for each person at 2x2', async () => {
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<WeekTile size="2x2" />);
    const grid = await screen.findByRole('table', { name: 'Jobs done each day' });
    // A cell for each day the board sends, for each person.
    expect(await within(grid).findAllByRole('cell', { name: /^Alex, / })).toHaveLength(2);
    expect(within(grid).getAllByRole('cell', { name: /^Fi, / })).toHaveLength(2);
  });

  it('tells a closed week in the past at 2x2', async () => {
    const { board } = choresHousehold();
    stubApi({
      ...choresStubs(),
      'GET /people': family,
      'GET /chores': () => ({ ...board, weekStart: '2020-01-06', weekEnd: '2020-01-12' }),
    });
    renderUi(<WeekTile size="2x2" settings={{ date: '2020-01-06' }} />);
    expect(await screen.findByText('done')).toBeVisible();
    expect(screen.queryByText(/so far|Still open|This week|Last week the family/)).toBeNull();
  });

  it('shows no stars for a person the race hides', async () => {
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<WeekTile size="2x1" />);
    expect(await screen.findByLabelText(/Fi: 1 of 2 jobs done/)).toBeVisible();
    expect(screen.getAllByText('6 ★')).toHaveLength(2);
  });

  it('says so when the week cannot be read', async () => {
    stubApi({ ...choresStubs(), 'GET /chores': () => refuse(500, 'Down') });
    renderUi(<WeekTile size="2x1" />);
    expect(await screen.findByText('Could not load')).toBeVisible();
  });
});

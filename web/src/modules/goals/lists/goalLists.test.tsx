import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalAsk,
  goalEntry,
  goalEntryList,
  goalList,
  goalTrack,
  goalUnit,
} from '@/test/wireFixtures';
import type { TileSize } from '@/shared/ds';
import { parseAllGoals } from '../widgets/allWidget';
import { ActivityTile } from './ActivityTile';
import { AllGoalsTile, AllGoalsView } from './AllGoalsTile';
import { DueTile } from './DueTile';

const none = {} as Record<string, never>;

/*
jsdom has no layout. This stands in for one: every box is `box` tall, and the nth child of a box is 40 tall and sits under the ones before it.
*/
function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    return { top: 0, bottom: place < 0 ? box : (place + 1) * 40, height: 40 } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const quiet = goalTrack();
delete quiet.ask;

const money = goal({
  unit: goalUnit({ kind: 'money', label: '$' }),
  tracks: [
    goalTrack({
      standing: '$412 of $500',
      standingInWords: 'Nearly there',
      ask: goalAsk({ short: 'Add $88 by Sunday', textInWords: 'Keep saving' }),
    }),
  ],
});

// Takes the settings a tile is given and draws every goal whatever they are.
function EveryGoalTile(tile: { settings: Record<string, never>; size: TileSize }) {
  return <AllGoalsTile settings={{ module: '' }} size={tile.size} />;
}

describe('the goal list tiles', () => {
  it.each([
    ['Our goals', '2x1', EveryGoalTile, 'Read twelve books'],
    ['Our goals', '2x2', EveryGoalTile, 'Walk three times a week'],
    ['Still to do', '1x1', DueTile, 'still to do'],
    ['Still to do', '2x1', DueTile, 'Read twelve books'],
    ['Still to do', '2x2', DueTile, 'By Dec 31'],
    ['Lately', '1x1', ActivityTile, 'logged this week'],
    ['Lately', '2x1', ActivityTile, 'Read twelve books'],
    ['Lately', '2x2', ActivityTile, 'Yesterday'],
  ] as const)('%s draws at %s', async (label, size, Tile, text) => {
    stubApi({
      ...goalsStubs(),
      'GET /goal-entries': () =>
        goalEntryList({
          entries: [
            goalEntry({
              id: 1,
              goalId: 1,
              goalTitle: 'Read twelve books',
              enteredAt: '2026-12-13T19:30:00Z',
              on: '2026-12-13',
            }),
          ],
        }),
    });
    renderUi(<Tile settings={none} size={size} />);
    expect(await screen.findByText(label)).toBeVisible();
    const found = await screen.findAllByText(text, { exact: false });
    expect(found.length).toBeGreaterThan(0);
  });

  it('says so when there is nothing to do', async () => {
    stubApi({
      ...goalsStubs(),
      'GET /goals': () => goalList({ goals: [goal({ tracks: [quiet] })] }),
    });
    renderUi(<DueTile settings={none} size="2x1" />);
    expect(await screen.findByText('Nothing left to do')).toBeVisible();
  });

  it('shows nothing logged when there are no entries', async () => {
    stubApi({ ...goalsStubs(), 'GET /goal-entries': () => goalEntryList({ entries: [] }) });
    renderUi(<ActivityTile settings={none} size="2x1" />);
    expect(await screen.findByText('Nothing logged yet')).toBeVisible();
  });

  it('never shows an amount of money', async () => {
    stubApi({
      ...goalsStubs(),
      'GET /goals': () => goalList({ goals: [money] }),
    });
    renderUi(<DueTile settings={none} size="2x1" />);
    expect(await screen.findByText('Keep saving')).toBeVisible();
    expect(screen.queryByText(/\$88/)).not.toBeInTheDocument();
  });

  it('says so when the goals cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down') });
    renderUi(<AllGoalsTile settings={{ module: '' }} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
  });
});

describe('the Our goals tile and a module', () => {
  it.each([
    { name: 'with no module asks for every goal', module: '', asked: 'state=active' },
    {
      name: 'with a module asks for the goals that follow it',
      module: 'money',
      asked: 'state=active&module=money',
    },
  ])('$name', async ({ module, asked }) => {
    const reads: string[] = [];
    stubApi({
      ...goalsStubs(),
      'GET /goals': ({ query }) => {
        reads.push(query.toString());
        return goalList({ goals: [] });
      },
    });
    renderUi(<AllGoalsTile settings={{ module }} size="2x1" />);
    expect(await screen.findByText('No goals yet')).toBeVisible();
    expect(reads).toEqual([asked]);
  });

  it.each([
    { name: 'keeps a module id', raw: { module: 'money' }, kept: 'money' },
    { name: 'drops what is not an id', raw: { module: 'Money Goals!' }, kept: '' },
    { name: 'drops a number', raw: { module: 3 }, kept: '' },
    { name: 'reads nothing as every goal', raw: undefined, kept: '' },
  ])('settings $name', ({ raw, kept }) => {
    expect(parseAllGoals(raw)).toEqual({ module: kept });
  });
});

describe('AllGoalsView', () => {
  const { goals } = goalsHousehold();
  it.each([
    { box: 400, shown: 4, more: null },
    { box: 120, shown: 2, more: '+2 more' },
    { box: 40, shown: 1, more: '+3 more' },
  ])('in $box lists $shown goals and says $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(<AllGoalsView goals={goals} size="2x1" people={[]} />);
    expect(goals.filter((goal) => screen.queryByText(goal.title) !== null)).toHaveLength(shown);
    if (more) expect(screen.getByText(more)).toBeVisible();
    else expect(screen.queryByText(/more$/)).toBeNull();
  });

  // A 2x2 says it as the chip on the row, a 2x1 as the dot's name.
  it.each([
    { size: '2x2' as const, find: () => screen.getByText('Ended Mar 10') },
    { size: '2x1' as const, find: () => screen.getByLabelText('Ended Mar 10') },
  ])(
    'in a $size says a goal everyone has left ended, though it sends no tracks',
    ({ size, find }) => {
      layout(400);
      const left = goal({ ownerIds: [], endedOn: '2026-03-10', tracks: [] });
      renderUi(<AllGoalsView goals={[left]} size={size} people={[]} />);
      expect(find()).toBeInTheDocument();
    },
  );
});

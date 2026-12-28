import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import {
  goal,
  goalAmountsOpen,
  goalDetail,
  goalEntry,
  goalEntryList,
  goalPerson,
  goalStep,
  goalTrack,
  goalTrackCan,
  goalType,
  goalUnit,
  personList,
} from '@/test/wireFixtures';
import { refuse } from '@/test/stubApi';
import { renderUi, stubApi } from '@/test/renderUi';
import { eachSeries } from '@/test/goalSeries';
import { GoalSheetView } from './GoalSheetView';

const sheet = (subject: string | undefined) => (
  <GoalSheetView subject={subject} onClose={vi.fn()} />
);

function plan() {
  const ticked: { stepId: number; isDone: boolean }[] = [];
  const items = [
    goalStep({ id: 1, title: 'Buy marshmallows', sortOrder: 1 }),
    goalStep({ id: 2, title: 'Check the car', sortOrder: 2, isGate: true }),
    goalStep({ id: 3, title: 'Pack the tent', sortOrder: 3, isDone: true }),
    goalStep({ id: 4, title: 'Find the lantern', sortOrder: 4 }),
    goalStep({ id: 5, title: 'Wash the cooler', sortOrder: 5 }),
    goalStep({ id: 6, title: 'Book the site', sortOrder: 6 }),
  ];
  stubApi({
    ...goalsStubs(),
    ...eachSeries(() =>
      goalDetail({ ...goal({ id: 7, seriesId: 7, shape: 'steps' }), steps: items }),
    ),
    'PUT /goals/{id}/steps/{stepId}': ({ path, body }) => {
      ticked.push({ stepId: Number(path['stepId']), isDone: body.isDone });
      return goalDetail();
    },
  });
  return ticked;
}

describe('GoalSheetView', () => {
  it('shows a goal from its series with what was logged', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    expect(await screen.findByText('What has happened')).toBeVisible();
    expect(screen.getByText('Read twelve books')).toBeVisible();
    expect(screen.getByText('About this goal')).toBeVisible();
  });

  it.each([
    { name: 'a target that waits', next: '6 books from next week', isShown: true },
    { name: 'no change waiting', next: undefined, isShown: false },
  ])('says what a $name starts as, under where it stands', async ({ next, isShown }) => {
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...goal({ id: 1, seriesId: 1 }),
          tracks: [
            goalTrack({
              amounts: goalAmountsOpen({ beside: 'of 12 books', ...(next && { next }) }),
            }),
          ],
        }),
      ),
    });
    renderUi(sheet('1'));
    await screen.findByText('Where it stands');
    expect(screen.queryByText('6 books from next week') !== null).toBe(isShown);
  });

  it.each([
    {
      name: 'a person whose only owner left',
      audience: 'people' as const,
      ended: true,
      family: false,
    },
    { name: 'the household', audience: 'household' as const, ended: false, family: true },
  ])(
    'says whose track ended for $name, and the whole family only for the household',
    async ({ audience, ended, family }) => {
      const owner = personList().people[0];
      stubApi({
        ...goalsStubs(),
        ...eachSeries(() =>
          goalDetail({
            ...goal({ id: 1, seriesId: 1, audience, ownerIds: [] }),
            people:
              ended && owner
                ? [
                    goalPerson({
                      personId: owner.id,
                      name: owner.name,
                      role: 'owner',
                      leftOn: '2026-12-27',
                    }),
                  ]
                : [],
          }),
        ),
      });
      renderUi(sheet('1'));
      await screen.findByText('About this goal');
      expect(screen.queryByText(`${owner?.name ?? ''}'s track ended Dec 27`) !== null).toBe(ended);
      expect(screen.queryByText('The whole family') !== null).toBe(family);
    },
  );

  it('keeps Close and the way to log in the sheet, whatever the width', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    await screen.findByText('What has happened');
    expect(screen.getByRole('heading', { level: 1, name: 'Read twelve books' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Close' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Log' })).toBeVisible();
  });

  it('has no remove, since a goal is closed, never deleted', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    await screen.findByText('About this goal');
    expect(screen.queryByRole('button', { name: 'Remove' })).not.toBeInTheDocument();
  });

  it('says so when the goal cannot be loaded', async () => {
    stubApi({ ...goalsStubs(), ...eachSeries(() => refuse(500, 'Down')) });
    renderUi(sheet('1'));
    expect(await screen.findByText('Could not load the goal')).toBeVisible();
  });

  it('says there is no such goal for a subject that is not a series', () => {
    stubApi(goalsStubs());
    renderUi(sheet('sample-goal'));
    expect(screen.getByText('No such goal')).toBeVisible();
  });

  it('stays closed with no subject', () => {
    stubApi(goalsStubs());
    renderUi(sheet(undefined));
    expect(screen.queryByText('About this goal')).not.toBeInTheDocument();
  });

  it('names the helpers beside the owners', async () => {
    const books = goalsHousehold().goals[0] ?? goal();
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() => goalDetail({ ...books, ownerIds: [1], supportIds: [3] })),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText('Helping')).toBeVisible();
    expect(screen.getByText('Fi')).toBeVisible();
  });

  it('does not ask for a range that ends before it starts, for a goal not begun', async () => {
    const asked: string[] = [];
    const books = goalsHousehold().goals[0] ?? goal();
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() => goalDetail({ ...books, startOn: '2099-01-01' })),
      'GET /goals/{id}/entries': ({ query }) => {
        asked.push(String(query));
        return goalEntryList({ entries: [] });
      },
    });
    renderUi(sheet('1'));
    expect(await screen.findByText('Nothing logged yet')).toBeVisible();
    const range = new URLSearchParams(asked.at(-1));
    const from = range.get('from') ?? '';
    const to = range.get('to') ?? '';
    expect(from).toBe('2099-01-01');
    expect(to >= from).toBe(true);
  });

  it("asks for what was logged since the goal began, not only today's", async () => {
    const asked: unknown[] = [];
    stubApi({
      ...goalsStubs(),
      'GET /goals/{id}/entries': ({ query }) => {
        asked.push(String(query));
        return goalEntryList({ entries: [] });
      },
    });
    renderUi(sheet('1'));
    await screen.findByText('What has happened');
    expect(asked.at(-1)).toMatch(/from=\d{4}-\d\d-\d\d&to=/);
  });

  it("lists a checklist's steps in the sheet, as the tile does", async () => {
    const books = goalsHousehold().goals[0] ?? goal();
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...books,
          shape: 'steps',
          drawings: ['list'],
          steps: [
            goalStep({ id: 1, title: 'Book the ferry', isDone: true }),
            goalStep({ id: 2, title: 'Pack' }),
          ],
        }),
      ),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText('Book the ferry')).toBeVisible();
    expect(screen.getByText('Pack')).toBeVisible();
    expect(screen.queryByText('Nothing under it yet')).not.toBeInTheDocument();
  });

  it.each([
    { name: 'a sentence for one', value: 1000, decimals: 0, said: 'Logged 1 mile' },
    { name: 'a sentence for several', value: 4000, decimals: 0, said: 'Logged 4 miles' },
    { name: 'a whole amount, no decimals', value: 20_000, decimals: 2, said: 'Logged 20 miles' },
    { name: 'only the decimals it has', value: 2500, decimals: 2, said: 'Logged 2.5 miles' },
  ])('writes what was logged as $name', async ({ value, decimals, said }) => {
    const books = goalsHousehold().goals[0] ?? goal();
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...books,
          unit: goalUnit({ kind: 'distance', label: 'miles', decimals }),
        }),
      ),
      'GET /goals/{id}/entries': () =>
        goalEntryList({ entries: [goalEntry({ note: '', valueMilli: value })] }),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText(said)).toBeVisible();
  });

  it.each([
    { name: 'a parent is sent the amount', amount: '$62', said: '$62 logged' },
    { name: 'anyone else is sent none', amount: undefined, said: 'Logged' },
  ])('writes a money entry for $name', async ({ amount, said }) => {
    const books = goalsHousehold().goals[0] ?? goal();
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({ ...books, unit: goalUnit({ kind: 'money', label: '$', decimals: 2 }) }),
      ),
      'GET /goals/{id}/entries': () =>
        goalEntryList({
          entries: [
            goalEntry({
              note: '',
              valueMilli: 62_000,
              ...(amount !== undefined && { amount }),
            }),
          ],
        }),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText(said)).toBeVisible();
  });

  it('takes back a logged entry from the reopened sheet, and says why when it is refused', async () => {
    const user = userEvent.setup();
    const voided: number[] = [];
    stubApi({
      ...goalsStubs(),
      'GET /goals/{id}/entries': () =>
        goalEntryList({
          entries: [
            goalEntry({ id: 41, note: '', valueMilli: 1000, canVoid: true }),
            goalEntry({ id: 42, note: '', valueMilli: 2000, isVoided: true, canVoid: false }),
            goalEntry({ id: 43, note: '', valueMilli: 3000, origin: 'source', canVoid: false }),
          ],
        }),
      'DELETE /goal-entries/{id}': ({ path }) => {
        voided.push(Number(path['id']));
        return refuse(403, 'Only a parent can take that back.');
      },
    });
    renderUi(sheet('1'));
    expect(await screen.findAllByRole('button', { name: 'Undo' })).toHaveLength(1);
    await user.click(screen.getByRole('button', { name: 'Undo' }));
    expect(await screen.findByText('Only a parent can take that back.')).toBeVisible();
    expect(voided).toEqual([41]);
  });

  it.each([
    {
      name: 'a person took it back',
      entry: { isVoided: true, voidedById: 2 },
      said: 'Taken back by Jo',
    },
    { name: 'nobody is named', entry: { isVoided: true }, said: 'Taken back' },
    {
      name: 'a person who is not in the family',
      entry: { isVoided: true, voidedById: 99 },
      said: 'Taken back',
    },
    {
      name: 'a later entry replaced it',
      entry: { isVoided: true, isSuperseded: true },
      said: 'Replaced',
    },
  ])('says an entry was taken back when $name: $said', async ({ entry, said }) => {
    stubApi({
      ...goalsStubs(),
      'GET /goals/{id}/entries': () =>
        goalEntryList({
          entries: [
            goalEntry({ id: 1, note: 'Read a chapter', on: '2026-12-13' }),
            goalEntry({ id: 2, note: 'Read two chapters', on: '2026-12-12', ...entry }),
          ],
        }),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText('Read two chapters')).toBeVisible();
    expect(screen.getByText(said)).toBeVisible();
    // A live entry beside it says nothing of the kind.
    expect(screen.getByText('Read a chapter')).toBeVisible();
    expect(screen.queryAllByText(/^(Taken back|Replaced)/)).toHaveLength(1);
  });

  it.each([
    {
      typeKey: 'count',
      shape: 'total' as const,
      words: 'Add up things as you do them, like books read.',
    },
    { typeKey: 'habit', shape: 'total' as const, words: 'Do it as often as you set, each week.' },
    { typeKey: 'checklist', shape: 'steps' as const, words: 'Tick off a list of steps.' },
    { typeKey: 'countdown', shape: 'date' as const, words: 'Count the days to something.' },
  ])(
    'says what a $typeKey goal is in the words the add form uses',
    async ({ typeKey, shape, words }) => {
      stubApi({
        ...goalsStubs(),
        'GET /goal-types': () => ({
          types: [
            goalType({ key: 'count', blurb: 'Add up things as you do them, like books read.' }),
            goalType({ key: 'habit', blurb: 'Do it as often as you set, each week.' }),
            goalType({ key: 'checklist', blurb: 'Tick off a list of steps.' }),
            goalType({ key: 'countdown', blurb: 'Count the days to something.' }),
          ],
        }),
        ...eachSeries(() => goalDetail({ ...goal({ id: 1, seriesId: 1, typeKey, shape }) })),
      });
      renderUi(sheet('1'));
      expect(await screen.findByText(words)).toBeVisible();
      expect(screen.queryByText('Reach a number')).not.toBeInTheDocument();
    },
  );

  it('logs a habit from the sheet, with the Log right under what it shows', async () => {
    const logged: unknown[] = [];
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...goal({
            id: 8,
            seriesId: 8,
            title: 'Swim once a week',
            unit: goalUnit({ kind: 'count', label: 'times', stepMilli: 1000 }),
          }),
          tracks: [goalTrack({ trackId: 21, can: goalTrackCan({ logPersonIds: [1] }) })],
        }),
      ),
      'POST /goals/{id}/entries': ({ body }) => {
        logged.push(body);
        return goalEntry({ id: 90 });
      },
    });
    renderUi(sheet('8'));
    await userEvent.click(await screen.findByRole('button', { name: 'Log' }));
    await waitFor(() => {
      expect(logged).toEqual([{ trackId: 21, valueMilli: 1000 }]);
    });
  });

  describe('a checklist', () => {
    it('lists every step whole, the parent step apart and last with its lock', async () => {
      plan();
      renderUi(sheet('7'));
      const steps = await screen.findByRole('list', { name: 'Steps' });
      expect(
        within(steps)
          .getAllByRole('listitem')
          .map((item) => item.textContent),
      ).toEqual(
        [
          'Buy marshmallows',
          'Find the lantern',
          'Wash the cooler',
          'Book the site',
          'Pack the tent',
        ].map((title) => title),
      );
      const parents = screen.getByRole('list', { name: 'Parent steps' });
      expect(within(parents).getByText('Check the car')).toBeVisible();
      expect(within(parents).getByLabelText('Only a parent ticks this')).toBeVisible();
      expect(screen.queryByText(/\+\d+ more/)).toBeNull();
    });

    it('ticks a step from the sheet', async () => {
      const ticked = plan();
      renderUi(sheet('7'));
      await userEvent.click(await screen.findByRole('button', { name: 'Tick Find the lantern' }));
      await waitFor(() => {
        expect(ticked).toEqual([{ stepId: 4, isDone: true }]);
      });
    });
  });
});

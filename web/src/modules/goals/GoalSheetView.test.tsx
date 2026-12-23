import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import {
  goal,
  goalDetail,
  goalEntry,
  goalEntryList,
  goalStep,
  goalType,
  goalUnit,
} from '@/test/wireFixtures';
import { refuse } from '@/test/stubApi';
import { renderUi, stubApi } from '@/test/renderUi';
import { GoalSheetView } from './GoalSheetView';

const sheet = (subject: string | undefined) => (
  <GoalSheetView subject={subject} onClose={vi.fn()} />
);

describe('GoalSheetView', () => {
  it('shows a goal from its series with what was logged', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    expect(await screen.findByText('What has happened')).toBeVisible();
    expect(screen.getByText('Read twelve books')).toBeVisible();
    expect(screen.getByText('About this goal')).toBeVisible();
  });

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
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => refuse(500, 'Down') });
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
      'GET /goal-series/{id}': () => goalDetail({ ...books, ownerIds: [1], supportIds: [3] }),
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
      'GET /goal-series/{id}': () => goalDetail({ ...books, startOn: '2099-01-01' }),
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
      'GET /goal-series/{id}': () =>
        goalDetail({
          ...books,
          shape: 'steps',
          drawings: ['list'],
          steps: [
            goalStep({ id: 1, title: 'Book the ferry', isDone: true }),
            goalStep({ id: 2, title: 'Pack' }),
          ],
        }),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText('Book the ferry')).toBeVisible();
    expect(screen.getByText('Pack')).toBeVisible();
    expect(screen.queryByText('Nothing under it yet')).not.toBeInTheDocument();
  });

  it.each([
    { name: 'a sentence for one', value: 1000, said: 'Logged 1 mile' },
    { name: 'a sentence for several', value: 4000, said: 'Logged 4 miles' },
  ])('writes what was logged as $name', async ({ value, said }) => {
    const books = goalsHousehold().goals[0] ?? goal();
    stubApi({
      ...goalsStubs(),
      'GET /goal-series/{id}': () =>
        goalDetail({
          ...books,
          unit: goalUnit({ kind: 'distance', label: 'miles', decimals: 0 }),
        }),
      'GET /goals/{id}/entries': () =>
        goalEntryList({ entries: [goalEntry({ note: '', valueMilli: value })] }),
    });
    renderUi(sheet('1'));
    expect(await screen.findByText(said)).toBeVisible();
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
        'GET /goal-series/{id}': () =>
          goalDetail({ ...goal({ id: 1, seriesId: 1, typeKey, shape }) }),
      });
      renderUi(sheet('1'));
      expect(await screen.findByText(words)).toBeVisible();
      expect(screen.queryByText('Reach a number')).not.toBeInTheDocument();
    },
  );
});

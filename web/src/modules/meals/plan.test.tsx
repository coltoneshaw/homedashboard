import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { useState } from 'react';
import { renderModule, renderUi } from '@/test/renderUi';
import { refuse, stubApi } from '@/test/stubApi';
import { addDays } from '@/lib/dates';
import { mealToBuy, mealPlanPrep, session } from '@/test/wireFixtures';
import { ArrangeButton, Board, BoardPage, defineModule, useBoardLayout } from '@/shared/board';
import { freeDay, planStub, recipeDay } from '@/test/mealsPlan';
import { TonightTile } from './TonightTile';
import { mealsModule } from './module';
import { nightOf } from './planDays';

// The default clock is Monday, December 14, 2026, a little after noon in the household's zone.
const week = {
  0: recipeDay({ title: 'Chicken fajitas', serveTime: '17:30', totalMin: 30 }),
  1: recipeDay({
    title: 'Crock pot pulled pork',
    recipeId: 2,
    cookPersonId: 1,
    serveTime: '18:00',
    totalMin: 480,
    toBuy: mealToBuy({ count: 3 }),
    prep: [mealPlanPrep({ id: 7, text: 'Start', atTime: '09:00', doOn: '2026-12-15' })],
  }),
  2: freeDay('Leftovers'),
  3: {
    ...freeDay('Tacos'),
    recipeId: 3,
    totalMin: 25,
    toBuy: mealToBuy({ count: 1, firstName: 'buns' }),
  },
};

function Host({ widget, size }: { widget: string; size: '2x1' | '1x2' }) {
  return <BoardPage board="host" title="Host" defaults={[{ id: widget, widget, size }]} />;
}
const tonightHost = defineModule({
  id: 'host',
  name: 'Host',
  routes: [{ path: '/tonight', Component: () => <Host widget="meals.tonight" size="2x1" /> }],
});
const saturdayHost = defineModule({
  id: 'sathost',
  name: 'Host',
  routes: [
    {
      path: '/sat',
      Component: () => (
        <BoardPage
          board="sat"
          title="Host"
          defaults={[
            {
              id: 'meals.tonight',
              widget: 'meals.tonight',
              size: '2x1',
              settings: { day: '2026-12-19' },
            },
          ]}
        />
      ),
    },
  ],
});
const weekHost = defineModule({
  id: 'weekhost',
  name: 'Host',
  routes: [{ path: '/week', Component: () => <Host widget="meals.week" size="1x2" /> }],
});

const defaults = [{ id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' }] as const;
function Arrangeable() {
  const [isArranging, setArranging] = useState(false);
  const layout = useBoardLayout('arrangehost', { defaults });
  return (
    <>
      <ArrangeButton isArranging={isArranging} onChange={setArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </>
  );
}
const arrangeHost = defineModule({
  id: 'arrangehost',
  name: 'Host',
  routes: [{ path: '/arrange', Component: Arrangeable }],
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('Dinner tonight', () => {
  it.each([
    {
      name: 'a recipe day with a cook and a time',
      day: week[0],
      shown: ['Chicken fajitas', 'Jo cooks', '5:30 PM', '30 minutes'],
      gone: ['Buy 3'],
    },
    {
      name: 'a free title day: no recipe to open',
      day: week[2],
      shown: ['Leftovers'],
      gone: [/cooks/, /AM|PM/, /minutes/],
    },
    {
      name: 'a recipe day with no cook and no time',
      day: { ...freeDay('Chicken fajitas'), recipeId: 1, totalMin: 30 },
      shown: ['Chicken fajitas'],
      gone: [/cooks/, /AM|PM/],
    },
  ])('shows $name', async ({ day, shown, gone }) => {
    renderModule(tonightHost, {
      at: '/tonight',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub({ 0: day }) },
    });
    await screen.findByRole('heading', { name: shown[0] ?? '' });
    for (const text of shown.slice(1)) expect(screen.getByText(text)).toBeVisible();
    for (const text of gone) expect(screen.queryByText(text)).toBeNull();
  });

  it('says so when nothing is planned', async () => {
    renderModule(tonightHost, {
      at: '/tonight',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub({}) },
    });
    expect(await screen.findByRole('heading', { name: 'Not planned yet' })).toBeVisible();
  });

  it('opens a recipe day without any other dinner steps, and a free title day has no Recipe button', async () => {
    renderModule(tonightHost, {
      at: '/tonight',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub({ 0: week[0] }) },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Recipe' }));
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(within(sheet).queryByText('Start the rice.')).toBeNull();
  });

  it('has no Recipe button for a free title', async () => {
    renderModule(tonightHost, {
      at: '/tonight',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub({ 0: week[2] }) },
    });
    await screen.findByRole('heading', { name: 'Leftovers' });
    expect(screen.queryByRole('button', { name: 'Recipe' })).toBeNull();
  });

  it('says why it could not load', async () => {
    renderModule(tonightHost, {
      at: '/tonight',
      beside: [mealsModule],
      api: { 'GET /meals/plan': () => refuse(500, 'The plan is down.') },
    });
    expect(await screen.findByText(/Could not load tonight/)).toBeVisible();
  });

  it('is not a target while the board is arranged', async () => {
    renderModule(arrangeHost, {
      at: '/arrange',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub({ 0: week[0] }) },
    });
    expect(
      await screen.findByRole('button', { name: 'Open the recipe for Chicken fajitas' }),
    ).toBeVisible();
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(await screen.findByRole('button', { name: 'Add a tile' })).toBeVisible();
    expect(
      screen.queryByRole('button', { name: 'Open the recipe for Chicken fajitas' }),
    ).toBeNull();
  });
});

const wednesday = () => session({ serverTime: '2026-12-16T19:00:00Z' });
const drawnRows = () =>
  screen
    .getAllByText(/^(Tonight|Mon|Tue|Wed|Thu|Fri|Sat|Sun)$/)
    .map((day) => [day.textContent, day.nextElementSibling?.textContent]);

describe('Dinner on a set day', () => {
  it.each([
    { name: 'nothing planned', planned: {}, heading: 'Not planned yet' },
    { name: 'a dinner planned', planned: { 5: freeDay('Pizza night') }, heading: 'Pizza night' },
  ])('names the night with $name', async ({ planned, heading }) => {
    renderModule(saturdayHost, {
      at: '/sat',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub(planned) },
    });
    expect(await screen.findByRole('heading', { name: heading })).toBeVisible();
    expect(screen.getByText('Dinner Sat')).toBeVisible();
    expect(screen.queryByText('Dinner tonight')).toBeNull();
  });

  it.each([
    { name: 'a set day', day: '2026-12-19', label: 'Dinner Sat', asked: '2026-12-19' },
    { name: 'an impossible day', day: '2026-02-31', label: 'Dinner tonight', asked: '2026-12-14' },
    { name: 'words, not a day', day: 'soon', label: 'Dinner tonight', asked: '2026-12-14' },
  ])('on $name shows $label', async ({ day, label, asked }) => {
    const plan = planStub({});
    const from: string[] = [];
    stubApi({
      'GET /meals/plan': (request) => {
        from.push(request.query.get('from') ?? '');
        return plan(request);
      },
    });
    renderUi(<TonightTile settings={{ day }} size="2x1" />, { modules: [mealsModule] });
    expect(await screen.findByText(label)).toBeVisible();
    // The week asked for holds the day shown.
    expect(from.some((first) => first <= asked && asked <= addDays(first, 6))).toBe(true);
  });

  it.each([
    { day: '2026-12-14', night: undefined },
    { day: '2026-12-19', night: 'Sat' },
    { day: '2026-12-21', night: 'Dec 21' },
    { day: '2026-12-10', night: 'Dec 10' },
  ])('calls $day $night', ({ day, night }) => {
    expect(nightOf(day, '2026-12-14')).toBe(night);
  });
});

describe('Next dinners', () => {
  it.each([
    {
      name: 'on a Monday it lists tonight to Sunday',
      answers: {},
      first: 'Crock pot pulled pork',
      rows: [
        ['Tonight', 'Chicken fajitas'],
        ['Tue', 'Crock pot pulled pork'],
        ['Wed', 'Leftovers'],
        ['Thu', 'Tacos'],
        ['Fri', 'Not planned'],
        ['Sat', 'Not planned'],
        ['Sun', 'Not planned'],
      ],
    },
    {
      // The days already gone are not rows: seven from tonight, into next week.
      name: 'on a Wednesday it runs from tonight into next week',
      answers: { 'GET /session': wednesday },
      first: 'Tacos',
      rows: [
        ['Tonight', 'Chicken fajitas'],
        ['Thu', 'Crock pot pulled pork'],
        ['Fri', 'Leftovers'],
        ['Sat', 'Tacos'],
        ['Sun', 'Not planned'],
        ['Mon', 'Not planned'],
        ['Tue', 'Not planned'],
      ],
    },
  ])('$name', async ({ answers, first, rows }) => {
    renderModule(weekHost, {
      at: '/week',
      beside: [mealsModule],
      api: { ...answers, 'GET /meals/plan': planStub(week) },
    });
    await screen.findByText(first);
    expect(drawnRows()).toEqual(rows);
  });

  it('asks the server for the seven days from tonight', async () => {
    const asked: string[] = [];
    const stub = planStub(week);
    renderModule(weekHost, {
      at: '/week',
      beside: [mealsModule],
      api: {
        'GET /session': wednesday,
        'GET /meals/plan': (request) => {
          asked.push(`${request.query.get('from')} ${request.query.get('to')}`);
          return stub(request);
        },
      },
    });
    await screen.findByText('Crock pot pulled pork');
    // Once the server's clock is in, the read is from that night.
    expect(asked.at(-1)).toBe('2026-12-16 2026-12-22');
  });

  it('opens a recipe day from the sheet, and a free title day is not a button', async () => {
    renderModule(weekHost, {
      at: '/week',
      beside: [mealsModule],
      api: { 'GET /meals/plan': planStub(week) },
    });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Next dinners full screen' }),
    );
    const sheet = await screen.findByRole('dialog', { name: /Dinners this week/ });
    expect(within(sheet).getByText('Leftovers').closest('button')).toBeNull();
    expect(within(sheet).getAllByText('Not planned yet')).toHaveLength(3);
    await userEvent.click(within(sheet).getByRole('button', { name: /^.*Tacos Open the dinner$/ }));
    await waitFor(() => {
      expect(screen.getAllByRole('heading', { name: 'Tacos' }).length).toBeGreaterThan(0);
    });
  });
});

describe('the Meals page dinner cards', () => {
  it('draws every kind of day: marks for a recipe day, a plain card for a free title, an outline for none', async () => {
    renderModule(mealsModule, {
      at: '/meals',
      api: { 'GET /meals/plan': planStub(week) },
    });
    const cards = await screen.findByRole('heading', { name: 'Crock pot pulled pork' });
    expect(cards).toBeVisible();
    expect(screen.getByText('Alex cooks')).toBeVisible();
    expect(screen.getByText('Start by 9:00 AM')).toBeVisible();
    expect(screen.getByText('Buy 3')).toBeVisible();
    expect(screen.getByText('Buy buns')).toBeVisible();
    expect(screen.getByText('25 minutes')).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Leftovers' })).toBeVisible();
    expect(screen.getAllByText('Not planned yet')).toHaveLength(3);
    expect(screen.getByRole('heading', { name: 'Tonight · 5:30 PM' })).toBeVisible();
    expect(screen.queryByText('Start the rice.')).toBeNull();
  });

  it('titles the page with the household week', async () => {
    renderModule(mealsModule, { at: '/meals', api: { 'GET /meals/plan': planStub({}) } });
    expect(await screen.findByRole('heading', { name: /Meals · December 14 to 20/ })).toBeVisible();
  });

  it('opens a recipe day with what the day has and no steps', async () => {
    renderModule(mealsModule, { at: '/meals', api: { 'GET /meals/plan': planStub(week) } });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Crock pot pulled pork' }),
    );
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByRole('heading', { name: 'Crock pot pulled pork' })).toBeVisible();
    expect(within(sheet).getByText('8 hours')).toBeVisible();
    expect(within(sheet).queryByText('Start the rice.')).toBeNull();
  });
});

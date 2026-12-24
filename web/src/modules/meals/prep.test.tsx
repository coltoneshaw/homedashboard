import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { mealPlanPrep, mealRecipe, todoResult, todo } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { mealsModule } from './module';

// The default clock is Monday, December 14, 2026. Alex (1) and Jo (2) are parents, Fi (3) is a kid.
function day(overrides: { isDone?: boolean; personId?: number } = {}) {
  const { isDone = false, personId } = overrides;
  return {
    1: recipeDay({
      title: 'Crock pot pulled pork',
      recipeId: 2,
      cookPersonId: 2,
      prep: [
        mealPlanPrep({
          id: 7,
          text: 'Start',
          atTime: '09:00',
          doOn: '2026-12-15',
          ...(personId !== undefined && { personId }),
          ...(isDone && { doneAt: '2026-12-14T15:00:00Z' }),
        }),
      ],
    }),
  };
}

interface Sent {
  verb: string;
  id: string;
  body: unknown;
}

/**
A server that keeps the step and counts its reads of the plan: a read after a write
is the screen taking in what the server now says.
*/
function server(given: Parameters<typeof day>[0] = {}) {
  const sent: Sent[] = [];
  const state = { isDone: given.isDone ?? false, reads: 0 };
  const api: Stubs = {
    'GET /meals/plan': (request) => {
      state.reads += 1;
      return planStub(day({ ...given, isDone: state.isDone }))(request);
    },
    'GET /meals/recipes/{id}': () => mealRecipe(),
    'PUT /todos/{source}/{id}/done': ({ path, body }) => {
      sent.push({ verb: 'PUT', id: path['id'] ?? '', body });
      state.isDone = true;
      return todoResult({ todo: todo({ source: 'mealPrep', id: path['id'] ?? '' }) });
    },
    'DELETE /todos/{source}/{id}/done': ({ path }) => {
      sent.push({ verb: 'DELETE', id: path['id'] ?? '', body: undefined });
      state.isDone = false;
      return todoResult({ todo: todo({ source: 'mealPrep', id: path['id'] ?? '' }) });
    },
    'PUT /meals/prep/{id}/person': ({ path, body }) => {
      sent.push({ verb: 'GIVE', id: path['id'] ?? '', body });
      return mealPlanPrep({ id: Number(path['id'] ?? '') });
    },
  };
  return { sent, api, state };
}

/**
An answer held until the test lets it go: no clock is waited on.
*/
function hold() {
  let release: (() => void) | undefined;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
  const promise = new Promise<void>((resolve) => {
    release = resolve;
  });
  return {
    promise,
    release: () => {
      release?.();
    },
  };
}

describe('get-ahead steps on the week cards', () => {
  it.each([
    { name: 'ticks a step', isDone: false, verb: 'PUT', body: {} },
    { name: 'unticks a done step', isDone: true, verb: 'DELETE', body: undefined },
  ])('$name', async ({ isDone, verb, body }) => {
    const { sent, api } = server({ isDone });
    renderModule(mealsModule, { at: '/meals', api });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' }));
    await waitFor(() => {
      expect(sent).toEqual([{ verb, id: '7', body }]);
    });
  });

  it('names the person the step is for and lets the server judge', async () => {
    const { sent, api } = server({ personId: 3 });
    renderModule(mealsModule, { at: '/meals', api });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' }));
    await waitFor(() => {
      expect(sent).toEqual([{ verb: 'PUT', id: '7', body: { personId: 3 } }]);
    });
  });

  it('sends once when tapped twice before the first is answered', async () => {
    const { sent, api, state } = server();
    const answer = hold();
    renderModule(mealsModule, {
      at: '/meals',
      api: {
        ...api,
        'PUT /todos/{source}/{id}/done': async ({ path, body }) => {
          sent.push({ verb: 'PUT', id: path['id'] ?? '', body });
          await answer.promise;
          state.isDone = true;
          return todoResult({ todo: todo({ source: 'mealPrep', id: path['id'] ?? '' }) });
        },
      },
    });
    const step = await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' });
    const before = state.reads;
    await userEvent.click(step);
    await userEvent.click(step);
    answer.release();
    // The plan is read again once the tick is answered: the second tap had its chance by then.
    await waitFor(() => {
      expect(state.reads).toBeGreaterThan(before);
    });
    expect(sent).toHaveLength(1);
  });

  it.each([
    { status: 403, sentence: 'That step is not yours to tick.', serverDone: false },
    { status: 404, sentence: 'That step is gone.', serverDone: false },
    { status: 409, sentence: 'That step is already done.', serverDone: true },
  ])(
    'a tick refused with $status says "$sentence" and the step reads as the server has it',
    async ({ status, sentence, serverDone }) => {
      const { api, state } = server();
      renderModule(mealsModule, {
        at: '/meals',
        api: {
          ...api,
          'PUT /todos/{source}/{id}/done': () => {
            state.isDone = serverDone;
            return refuse(status, sentence);
          },
        },
      });
      await userEvent.click(await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' }));
      const dialog = await screen.findByRole('dialog', { name: 'Not changed' });
      expect(within(dialog).getByText(sentence)).toBeVisible();
      await userEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
      await waitFor(() => {
        expect(screen.getByRole('checkbox', { name: 'Start by 9:00 AM' })).toHaveAttribute(
          'aria-checked',
          String(serverDone),
        );
      });
    },
  );

  it('a kid ticking a step that is not theirs names its person, is refused, and the box stays open', async () => {
    const { api, sent } = server({ personId: 2 });
    renderModule(mealsModule, {
      at: '/meals',
      who: 'kid',
      api: {
        ...api,
        'PUT /todos/{source}/{id}/done': ({ path, body }) => {
          sent.push({ verb: 'PUT', id: path['id'] ?? '', body });
          return refuse(403, 'That step is not yours to tick.');
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' }));
    const dialog = await screen.findByRole('dialog', { name: 'Not changed' });
    expect(within(dialog).getByText('That step is not yours to tick.')).toBeVisible();
    // The screen writes no rule of its own: it sends the step's person and the server says no.
    expect(sent).toEqual([{ verb: 'PUT', id: '7', body: { personId: 2 } }]);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
    expect(screen.getByRole('checkbox', { name: 'Start by 9:00 AM' })).not.toBeChecked();
  });
});

async function openSheet(
  who: 'parent' | 'kid',
  { given = {}, over = {} }: { given?: Parameters<typeof day>[0]; over?: Stubs } = {},
) {
  const { sent, api } = server(given);
  renderModule(mealsModule, { at: '/meals', api: { ...api, ...over }, who });
  await userEvent.click(await screen.findByRole('button', { name: 'Open Crock pot pulled pork' }));
  const sheet = await screen.findByRole('dialog');
  return { sent, sheet };
}

describe('get-ahead steps on the dinner sheet', () => {
  it('ticks a step from the sheet', async () => {
    const { sent, sheet } = await openSheet('parent');
    await userEvent.click(await within(sheet).findByRole('checkbox', { name: /Start/ }));
    await waitFor(() => {
      expect(sent).toEqual([{ verb: 'PUT', id: '7', body: {} }]);
    });
  });

  it('lets a parent hand a step to a person, and back to the cook', async () => {
    const { sent, sheet } = await openSheet('parent', { given: { personId: 2 } });
    expect(within(sheet).getByRole('button', { name: 'Who does Start' })).toHaveTextContent(
      'Jo does it',
    );
    await userEvent.click(within(sheet).getByRole('button', { name: 'Who does Start' }));
    const ask = await screen.findByRole('dialog', { name: 'Start' });
    await userEvent.selectOptions(within(ask).getByRole('combobox', { name: 'Who does it' }), 'Fi');
    await userEvent.click(within(ask).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([{ verb: 'GIVE', id: '7', body: { personId: 3 } }]);
    });
  });

  it.each([
    { status: 409, sentence: 'That step is done.' },
    { status: 422, sentence: 'That person is not in the family.' },
  ])('a refused give ($status) says "$sentence"', async ({ status, sentence }) => {
    const { sheet } = await openSheet('parent', {
      over: { 'PUT /meals/prep/{id}/person': () => refuse(status, sentence) },
    });
    await userEvent.click(within(sheet).getByRole('button', { name: 'Who does Start' }));
    const ask = await screen.findByRole('dialog', { name: 'Start' });
    await userEvent.selectOptions(within(ask).getByRole('combobox', { name: 'Who does it' }), 'Fi');
    await userEvent.click(within(ask).getByRole('button', { name: 'Save' }));
    const refused = await screen.findByRole('dialog', { name: 'Not changed' });
    expect(within(refused).getByText(sentence)).toBeVisible();
  });

  it('says Anyone for a step with no person, to a parent', async () => {
    const { sheet } = await openSheet('parent');
    expect(within(sheet).getByRole('button', { name: 'Who does Start' })).toHaveTextContent(
      'Anyone',
    );
  });

  it('says who does a step and gives a kid no button to change it', async () => {
    const { sheet } = await openSheet('kid', { given: { personId: 3 } });
    expect(within(sheet).getByText('Fi does it')).toBeVisible();
    expect(within(sheet).queryByRole('button', { name: 'Who does Start' })).toBeNull();
  });
});

/**
A server that keeps the step: ticking it is read back by every screen that shows it.
*/
function keptStep(dayOffset: 0 | 1) {
  let isDone = false;
  const prepDay = recipeDay({
    title: 'Crock pot pulled pork',
    recipeId: 2,
    cookPersonId: 2,
  });
  const plan = (request: { query: URLSearchParams }) =>
    planStub({
      [dayOffset]: {
        ...prepDay,
        prep: [
          mealPlanPrep({
            id: 7,
            text: 'Start',
            atTime: '09:00',
            ...(isDone && { doneAt: '2026-12-14T15:00:00Z' }),
          }),
        ],
      },
    })(request);
  const api: Stubs = {
    'GET /meals/plan': plan,
    'GET /meals/recipes/{id}': () => mealRecipe(),
    'PUT /todos/{source}/{id}/done': () => {
      isDone = true;
      return todoResult({ todo: todo({ source: 'mealPrep', id: '7' }) });
    },
    'DELETE /todos/{source}/{id}/done': () => {
      isDone = false;
      return todoResult({ todo: todo({ source: 'mealPrep', id: '7' }) });
    },
  };
  return api;
}

const tonightHost = defineModule({
  id: 'tonighthost',
  name: 'Host',
  routes: [
    {
      path: '/tonight',
      Component: () => (
        <BoardPage
          board="host"
          title="Host"
          defaults={[{ id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' }]}
        />
      ),
    },
  ],
});

describe('a get-ahead step reads the same on every screen', () => {
  it('ticked on the week card, it is done on the dinner sheet', async () => {
    renderModule(mealsModule, { at: '/meals', api: keptStep(1) });
    const card = await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' });
    await userEvent.click(card);
    await waitFor(() => {
      expect(screen.getByRole('checkbox', { name: 'Start by 9:00 AM' })).toBeChecked();
    });
    await userEvent.click(screen.getByRole('button', { name: 'Open Crock pot pulled pork' }));
    const sheet = await screen.findByRole('dialog');
    expect(await within(sheet).findByRole('checkbox', { name: /Start/ })).toBeChecked();
  });

  it('ticked on the dinner sheet, it is done on the week card', async () => {
    renderModule(mealsModule, { at: '/meals', api: keptStep(1) });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Crock pot pulled pork' }),
    );
    const sheet = await screen.findByRole('dialog');
    await userEvent.click(await within(sheet).findByRole('checkbox', { name: /Start/ }));
    await waitFor(() => {
      expect(within(sheet).getByRole('checkbox', { name: /Start/ })).toBeChecked();
    });
    await userEvent.click(within(sheet).getByRole('button', { name: 'Close' }));
    await waitFor(() => {
      expect(screen.getByRole('checkbox', { name: 'Start by 9:00 AM' })).toBeChecked();
    });
  });

  it('ticked on Tonight, it is done on the dinner sheet and can be put back', async () => {
    renderModule(tonightHost, { at: '/tonight', beside: [mealsModule], api: keptStep(0) });
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Start by 9:00 AM' }));
    await waitFor(() => {
      expect(screen.getByRole('checkbox', { name: 'Start by 9:00 AM' })).toBeChecked();
    });
    await userEvent.click(screen.getByRole('button', { name: 'Recipe' }));
    const sheet = await screen.findByRole('dialog');
    const pill = await within(sheet).findByRole('checkbox', { name: /Start/ });
    expect(pill).toBeChecked();
    await userEvent.click(pill);
    await waitFor(() => {
      expect(within(sheet).getByRole('checkbox', { name: /Start/ })).not.toBeChecked();
    });
  });
});

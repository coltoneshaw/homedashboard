import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderModule } from '@/test/renderUi';
import type {
  FitnessNext,
  FitnessSession,
  FitnessSessionInput,
  FitnessSessionLiftInput,
  FitnessSessionSet,
  FitnessSessionSetInput,
} from '@/lib/wire';
import {
  fitnessComing,
  fitnessExercise,
  fitnessNext,
  fitnessNextLift,
  fitnessPlates,
  fitnessRecent,
  fitnessRegular,
  fitnessRegulars,
  fitnessStrengthList,
} from '@/test/wireFixtures';
import {
  fitnessSession,
  fitnessSessionLift,
  fitnessSessionSet,
  fitnessStrength,
  fitnessWorkoutDetail,
} from './fitnessFixtures';
import { fitnessModule } from './module';

const planned: FitnessNext = fitnessNext({
  personId: 1,
  day: '2026-12-16',
  kind: 'lift',
  isPlanned: true,
  regularId: 2,
  name: 'Workout B',
  lifts: [
    fitnessNextLift({
      exercise: 'Squat',
      sets: 5,
      reps: 5,
      tenths: 2500,
      stepTenths: 50,
      isAsPlanned: true,
      warmups: 3,
    }),
    fitnessNextLift({
      exercise: 'Deadlift',
      sets: 1,
      reps: 5,
      tenths: 3150,
      stepTenths: 100,
      isAsPlanned: true,
      warmups: 0,
    }),
  ],
});

/**
A session of one lift with these sets.
*/
function oneLift(...sets: FitnessSessionSet[]): FitnessSession[] {
  return [fitnessSession({ lifts: [fitnessSessionLift({ sets })] })];
}

function draw(
  sessions: FitnessSession[] = [fitnessSession()],
  startRefused?: string,
  writeRefused?: string,
) {
  const sent: { n: number; body: FitnessSessionSetInput }[] = [];
  const finished: number[] = [];
  const thrown: number[] = [];
  const added: string[] = [];
  const removed: number[] = [];
  const started: FitnessSessionInput[] = [];
  const lifts: FitnessSessionLiftInput[] = [];
  const moved: string[] = [];
  renderModule(fitnessModule, {
    at: '/fitness/lift',
    api: {
      'GET /fitness/sessions': () => ({ sessions }),
      'GET /fitness/strength': () =>
        fitnessStrengthList({
          lifts: [
            fitnessStrength({
              recent: [
                fitnessRecent({ day: '2026-12-09', topTenths: 2350 }),
                fitnessRecent({ day: '2026-12-16', topTenths: 2450 }),
              ],
            }),
          ],
          isKept: false,
        }),
      'GET /fitness/plates': ({ query }) =>
        fitnessPlates({
          weightUnit: 'lb',
          tenths: Number(query.get('tenths')),
          barTenth: 450,
          platesPerSideHundredths: [4500, 2500, 1000, 250],
        }),
      'PATCH /fitness/sessions/{id}/sets/{n}': ({ path, body }) => {
        sent.push({ n: Number(path['n']), body });
        if (writeRefused !== undefined) return refuse(404, writeRefused);
        return sessions[0]?.kind === 'run' ? sessions[0] : fitnessSession();
      },
      'POST /fitness/sessions/{id}/finish': ({ path }) => {
        finished.push(Number(path['id']));
        return fitnessWorkoutDetail();
      },
      'POST /fitness/sessions/{id}/lifts/{name}/sets': ({ path }) => {
        added.push(`${String(path['id'])} ${String(path['name'])}`);
        return writeRefused === undefined ? fitnessSession() : refuse(404, writeRefused);
      },
      'DELETE /fitness/sessions/{id}/sets/{n}': ({ path }) => {
        removed.push(Number(path['n']));
        return writeRefused === undefined ? fitnessSession() : refuse(422, writeRefused);
      },
      'DELETE /fitness/sessions/{id}': ({ path }) => {
        thrown.push(Number(path['id']));
      },
      'GET /fitness/regulars': () =>
        fitnessRegulars({
          regulars: [
            fitnessRegular({ id: 2, personId: 1, name: 'Workout B', kind: 'lift', lifts: [] }),
            fitnessRegular({ id: 3, personId: 1, name: 'Workout A', kind: 'lift', lifts: [] }),
            fitnessRegular({ id: 4, personId: 2, name: 'Upper', kind: 'lift', lifts: [] }),
            fitnessRegular({
              id: 5,
              personId: 2,
              name: 'Easy run',
              kind: 'run',
              plannedHundredthMiles: 300,
              lifts: [],
            }),
          ],
          isKept: false,
        }),
      'GET /fitness/coming': ({ query }) =>
        fitnessComing({
          personId: Number(query.get('personId')),
          sessions: query.get('personId') === '1' ? [planned] : [],
        }),
      'GET /fitness/next': ({ query }) => ({
        ...planned,
        personId: Number(query.get('personId')),
        isPlanned: false,
        regularId: Number(query.get('regularId')),
      }),
      'GET /fitness/exercises': () => ({
        exercises: [
          fitnessExercise({ name: 'Squat', sets: 5, reps: 5, tenths: 2500 }),
          fitnessExercise({ name: 'Bench press', sets: 3, reps: 8, tenths: 1350 }),
          fitnessExercise({ name: 'Plank', sets: 3, seconds: 60, tenths: 0 }),
        ],
      }),
      'POST /fitness/sessions/{id}/lifts': ({ body }) => {
        lifts.push(body);
        return fitnessSession();
      },
      'DELETE /fitness/sessions/{id}/lifts/{order}': ({ path }) => {
        moved.push(`remove ${String(path['order'])}`);
        return fitnessSession();
      },
      'POST /fitness/sessions/{id}/lifts/{order}/move': ({ path, body }) => {
        moved.push(`move ${String(path['order'])} to ${String(body.to)}`);
        return writeRefused === undefined ? fitnessSession() : refuse(404, writeRefused);
      },
      'POST /fitness/sessions': ({ body }) => {
        started.push(body);
        return startRefused === undefined ? fitnessSession() : refuse(409, startRefused);
      },
    },
  });
  return { sent, finished, thrown, added, removed, started, lifts, moved };
}

const run = fitnessSession({
  kind: 'run',
  title: 'Easy run',
  lifts: [
    fitnessSessionLift({
      name: 'Run',
      sets: [
        fitnessSessionSet({
          n: 1,
          seconds: 1800,
          hundredthMiles: 300,
          tenths: 0,
          done: false,
          isWarmup: false,
        }),
      ],
    }),
  ],
});

const threeLifts = fitnessSession({
  lifts: [
    fitnessSessionLift(),
    fitnessSessionLift({
      name: 'Bench press',
      order: 2,
      sets: [fitnessSessionSet({ n: 7, tenths: 1350 })],
    }),
    fitnessSessionLift({
      name: 'Plank',
      order: 3,
      sets: [fitnessSessionSet({ n: 8, seconds: 60, tenths: 0 })],
    }),
  ],
});

describe('LiftPage', () => {
  it('draws each lift with its round, the next weight and a button for every set', async () => {
    draw();
    expect(await screen.findByText('Squat')).toBeVisible();
    expect(screen.getByText('5 × 5')).toBeVisible();
    expect(screen.getByText('Next 240 lb')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Set 1, 5 reps at 240 lb, done' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Set 3, 5 reps at 240 lb' })).toBeVisible();
    expect(screen.queryByRole('button', { name: /at 45 lb/ })).not.toBeInTheDocument();
  });

  it('shows the warmup when it is chosen', async () => {
    draw();
    await userEvent.click(await screen.findByRole('radio', { name: 'Warmup' }));
    expect(screen.getByRole('button', { name: 'Set 1, 5 reps at 45 lb, done' })).toBeVisible();
  });

  it('marks a set done when it is tapped, and finishes the lift', async () => {
    const { sent, finished } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Set 3, 5 reps at 240 lb' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { n: 4, body: { reps: 5, tenths: 2400, isWarmup: false, done: true } },
      ]);
    });
    await userEvent.click(screen.getByRole('button', { name: 'Finish' }));
    await waitFor(() => {
      expect(finished).toEqual([7]);
    });
  });

  it.each<[string, string, { n: number; reps: number; done: boolean }]>([
    [
      'a done set takes one rep off',
      'Set 1, 5 reps at 240 lb, done',
      { n: 2, reps: 4, done: true },
    ],
    [
      'a set at fewer reps takes one more off',
      'Set 2, 4 reps at 240 lb, done',
      { n: 3, reps: 3, done: true },
    ],
  ])('on a second tap %s', async (_, name, { n, ...body }) => {
    const { sent } = draw();
    await userEvent.click(await screen.findByRole('button', { name }));
    await waitFor(() => {
      expect(sent).toEqual([{ n, body: { tenths: 2400, isWarmup: false, ...body } }]);
    });
  });

  it('adds a set to the end of a lift', async () => {
    const { added } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Add set' }));
    await waitFor(() => {
      expect(added).toEqual(['7 Squat']);
    });
  });

  it('removes the last set at once when it is not done', async () => {
    const { removed } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Remove set' }));
    await waitFor(() => {
      expect(removed).toEqual([6]);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('asks before removing a done last set', async () => {
    const { removed } = draw(
      oneLift(fitnessSessionSet({ n: 1, done: true }), fitnessSessionSet({ n: 2, done: true })),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Remove set' }));
    const dialog = await screen.findByRole('dialog', { name: 'Remove set' });
    expect(removed).toEqual([]);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(removed).toEqual([2]);
    });
  });

  it.each([
    ['a tapped set', 'Set 3, 5 reps at 240 lb'],
    ['an added set', 'Add set'],
    ['a removed set', 'Remove set'],
  ])('shows why %s was refused on its card', async (_, name) => {
    draw(undefined, undefined, 'That session is gone.');
    const card = await screen.findByRole('region', { name: 'Squat' });
    await userEvent.click(within(card).getByRole('button', { name }));
    expect(await within(card).findByText('That session is gone.')).toBeVisible();
  });

  it.each([
    {
      name: 'offers no remove on the only set of a lift',
      sessions: oneLift(fitnessSessionSet({ n: 1 })),
      round: undefined,
      missing: 'Remove set',
    },
    { name: 'adds no set to the warmup', sessions: undefined, round: 'Warmup', missing: 'Add set' },
  ])('$name', async ({ sessions, round, missing }) => {
    draw(sessions);
    await screen.findByRole('region', { name: 'Squat' });
    if (round !== undefined) await userEvent.click(screen.getByRole('radio', { name: round }));
    expect(screen.queryByRole('button', { name: missing })).toBeNull();
  });

  it('opens the weight of a set with the plates on the bar', async () => {
    draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Plates for set 4' }));
    const sheet = await screen.findByRole('dialog', { name: /Squat · set 4/ });
    expect(within(sheet).getByText('5 reps')).toBeVisible();
    expect(within(sheet).getByText(/240/)).toBeVisible();
    expect(within(sheet).getByRole('img')).toBeVisible();
  });

  it.each<[string, string[], number]>([
    ['typed on the pad', ['2', '5', '5'], 2550],
    ['with a point', ['2', '4', '2', '.', '5'], 2425],
    ['a step up', ['+5 lb'], 2450],
    ['a step down', ['-5 lb'], 2350],
    ['typed and fixed', ['2', '6', 'Delete', '5'], 250],
  ])('sets the weight of a set %s', async (_, presses, tenths) => {
    const { sent } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Plates for set 4' }));
    const sheet = await screen.findByRole('dialog', { name: /Squat · set 4/ });
    for (const name of presses) {
      await userEvent.click(within(sheet).getByRole('button', { name }));
    }
    await userEvent.click(within(sheet).getByRole('button', { name: 'Done' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.body).toMatchObject({ tenths, reps: 5, done: false });
  });

  it('takes a weight from the history', async () => {
    const { sent } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Plates for set 4' }));
    const sheet = await screen.findByRole('dialog', { name: /Squat · set 4/ });
    await userEvent.click(within(sheet).getByRole('radio', { name: 'History' }));
    await userEvent.click(within(sheet).getByRole('button', { name: 'Use 235 lb from Dec 9' }));
    await userEvent.click(within(sheet).getByRole('button', { name: 'Done' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.body).toMatchObject({ tenths: 2350 });
  });

  it('shows the planned lift with its next weights when no lift is started', async () => {
    draw([]);
    const lifts = await screen.findByRole('list', { name: 'Workout B lifts' });
    expect(
      within(lifts)
        .getAllByRole('listitem')
        .map((row) => row.textContent),
    ).toEqual(['Squat3 warmups5 x 5  250 lb', 'Deadlift1 x 5  315 lb']);
  });

  it.each([
    {
      name: 'Start begins the planned lift',
      press: () => screen.findByRole('button', { name: 'Start' }),
      body: { personId: 1, regularId: 2 },
    },
    {
      name: 'another lift begins that one',
      press: async () =>
        within(await screen.findByRole('list', { name: 'Other workouts for Jo' })).findByRole(
          'button',
          { name: /Open Upper/ },
        ),
      body: { personId: 2, regularId: 4 },
    },
    {
      name: 'a run begins that run',
      press: async () =>
        within(await screen.findByRole('list', { name: 'Other workouts for Jo' })).findByRole(
          'button',
          { name: /Open Easy run/ },
        ),
      body: { personId: 2, regularId: 5 },
    },
    {
      name: 'Blank lift begins an empty one',
      press: async () =>
        within(await screen.findByRole('list', { name: 'Other workouts for Jo' })).findByRole(
          'button',
          { name: /Open Blank lift/ },
        ),
      body: { personId: 2, title: 'Lift' },
    },
  ])('$name', async ({ press, body }) => {
    const { started } = draw([]);
    await userEvent.click(await press());
    await waitFor(() => {
      expect(started).toEqual([body]);
    });
  });

  it('shows why a start was refused', async () => {
    draw([], 'Jo has a lift open already.');
    await userEvent.click(await screen.findByRole('button', { name: 'Start' }));
    expect(await screen.findByText('Jo has a lift open already.')).toBeVisible();
  });

  it('asks before throwing a lift away', async () => {
    draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Throw away' }));
    const dialog = await screen.findByRole('dialog', { name: 'Throw this lift away?' });
    expect(within(dialog).getByText('The sets are not kept.')).toBeVisible();
  });

  it('throws the lift away once it is confirmed', async () => {
    const { thrown } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Throw away' }));
    const dialog = await screen.findByRole('dialog', { name: 'Throw this lift away?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Throw away' }));
    await waitFor(() => {
      expect(thrown).toEqual([7]);
    });
  });

  it('fills a known exercise with its next weight and adds it', async () => {
    const { lifts } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Add exercise' }));
    await userEvent.type(await screen.findByRole('combobox', { name: 'Exercise' }), 'bench press');
    await userEvent.tab();
    expect(screen.getByRole('textbox', { name: /^Weight/ })).toHaveValue('135');
    await userEvent.click(screen.getByRole('button', { name: 'Add exercise' }));
    await waitFor(() => {
      expect(lifts).toEqual([{ name: 'Bench press', sets: 3, reps: 8, tenths: 1350 }]);
    });
  });

  it.each([
    ['a timed known exercise', 'Plank', { name: 'Plank', sets: 3, seconds: 60, tenths: 0 }],
    ['a new name', 'Lunge', { name: 'Lunge', sets: 3, reps: 5, tenths: 0 }],
  ])('adds %s', async (_what, name, want) => {
    const { lifts } = draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Add exercise' }));
    await userEvent.type(await screen.findByRole('combobox', { name: 'Exercise' }), name);
    await userEvent.tab();
    await userEvent.click(screen.getByRole('button', { name: 'Add exercise' }));
    await waitFor(() => {
      expect(lifts).toEqual([want]);
    });
  });

  it.each([
    ['moves an exercise up', 'Bench press', 'Move up', 'move 2 to 1'],
    ['moves an exercise down', 'Squat', 'Move down', 'move 1 to 2'],
  ])('%s', async (_what, name, item, want) => {
    const { moved } = draw([threeLifts]);
    await userEvent.click(await screen.findByRole('button', { name: `${name} options` }));
    await userEvent.click(await screen.findByRole('menuitem', { name: item }));
    await waitFor(() => {
      expect(moved).toEqual([want]);
    });
  });

  it('shows why a move was refused on its card', async () => {
    draw([threeLifts], undefined, 'That session is gone.');
    await userEvent.click(await screen.findByRole('button', { name: 'Squat options' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Move down' }));
    const card = screen.getByRole('region', { name: 'Squat' });
    expect(await within(card).findByText('That session is gone.')).toBeVisible();
  });

  it.each([
    ['the first exercise up', threeLifts, 'Squat', 'Move up'],
    ['the last exercise down', threeLifts, 'Plank', 'Move down'],
    ['the only exercise', fitnessSession(), 'Squat', 'Remove exercise'],
  ])('cannot move or remove %s', async (_what, session, name, item) => {
    draw([session]);
    await userEvent.click(await screen.findByRole('button', { name: `${name} options` }));
    expect(await screen.findByRole('menuitem', { name: item })).toBeDisabled();
  });

  it('drops an old refusal once a different write goes through', async () => {
    const { moved } = draw([threeLifts], undefined, 'That session is gone.');
    const card = await screen.findByRole('region', { name: 'Squat' });
    await userEvent.click(within(card).getByRole('button', { name: 'Add set' }));
    expect(await within(card).findByText('That session is gone.')).toBeVisible();
    await userEvent.click(within(card).getByRole('button', { name: 'Squat options' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Remove exercise' }));
    const dialog = await screen.findByRole('dialog', { name: 'Remove Squat?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(moved).toEqual(['remove 1']);
    });
    await waitFor(() => {
      expect(screen.queryByText('That session is gone.')).toBeNull();
    });
  });

  it('removes an exercise once it is confirmed', async () => {
    const { moved } = draw([threeLifts]);
    await userEvent.click(await screen.findByRole('button', { name: 'Bench press options' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Remove exercise' }));
    const dialog = await screen.findByRole('dialog', { name: 'Remove Bench press?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(moved).toEqual(['remove 2']);
    });
  });

  it('shows a kid the refusal and no sets', async () => {
    renderModule(fitnessModule, {
      at: '/fitness/lift',
      who: 'kid',
      api: {
        'GET /fitness/sessions': () => refuse(403, 'Fitness is for the parents.'),
      },
    });
    expect(await screen.findByText('Fitness is for the parents.')).toBeVisible();
    expect(screen.queryByRole('button', { name: /^Set 1/ })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Finish' })).toBeNull();
  });

  it('draws a run as one card with its time and miles and no sets to add', async () => {
    draw([run]);
    const card = await screen.findByRole('region', { name: 'Easy run' });
    expect(within(card).getByText('3.00 mi in 30:00 · 10:00 /mi')).toBeVisible();
    expect(screen.queryByRole('radiogroup', { name: 'Sets' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Add exercise' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Finish' })).toBeEnabled();
  });

  it.each([
    { press: 'More 15 s', body: { seconds: 1815, hundredthMiles: 300, done: false } },
    { press: 'Less 15 s', body: { seconds: 1785, hundredthMiles: 300, done: false } },
    { press: 'More 0.1 mi', body: { seconds: 1800, hundredthMiles: 310, done: false } },
    { press: 'Less 0.1 mi', body: { seconds: 1800, hundredthMiles: 290, done: false } },
  ])('$press changes the run', async ({ press, body }) => {
    const { sent } = draw([run]);
    await userEvent.click(await screen.findByRole('button', { name: press }));
    await waitFor(() => {
      expect(sent).toEqual([{ n: 1, body: { ...body, tenths: 0 } }]);
    });
  });

  it.each([
    { field: 'Time', now: '30:00', typed: '37:12', body: { seconds: 2232, hundredthMiles: 300 } },
    { field: 'Time', now: '30:00', typed: '45', body: { seconds: 2700, hundredthMiles: 300 } },
    { field: 'Miles', now: '3.00', typed: '4.2', body: { seconds: 1800, hundredthMiles: 420 } },
  ])('a tap on $field opens it to type $typed', async ({ field, now, typed, body }) => {
    const { sent } = draw([run]);
    await userEvent.click(await screen.findByRole('button', { name: `${field} ${now}` }));
    const box = screen.getByRole('textbox', { name: field });
    await userEvent.clear(box);
    await userEvent.type(box, typed);
    await userEvent.keyboard('{Enter}');
    await waitFor(() => {
      expect(sent).toEqual([{ n: 1, body: { ...body, done: false, tenths: 0 } }]);
    });
  });

  it('saves at once when a press reaches the limit', async () => {
    const short = fitnessSession({
      ...run,
      lifts: [
        fitnessSessionLift({
          name: 'Run',
          sets: [
            fitnessSessionSet({
              n: 1,
              seconds: 10,
              hundredthMiles: 300,
              tenths: 0,
              done: false,
              isWarmup: false,
            }),
          ],
        }),
      ],
    });
    const { sent } = draw([short]);
    await userEvent.click(await screen.findByRole('button', { name: 'Less 15 s' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { n: 1, body: { seconds: 1, hundredthMiles: 300, done: false, tenths: 0 } },
      ]);
    });
  });

  it('shows a refused save and goes back to the saved run', async () => {
    const { sent } = draw([run], undefined, 'That run is too long.');
    await userEvent.click(await screen.findByRole('button', { name: 'More 15 s' }));
    expect(await screen.findByText('That run is too long.')).toBeVisible();
    expect(sent).toHaveLength(1);
    expect(screen.getByRole('button', { name: 'Time 30:00' })).toBeVisible();
  });

  it('keeps the number when what was typed is not one', async () => {
    const { sent } = draw([run]);
    await userEvent.click(await screen.findByRole('button', { name: 'Time 30:00' }));
    const box = screen.getByRole('textbox', { name: 'Time' });
    await userEvent.clear(box);
    await userEvent.type(box, 'soon{Enter}');
    expect(await screen.findByRole('button', { name: 'Time 30:00' })).toBeVisible();
    expect(sent).toEqual([]);
  });

  it('finishes a run', async () => {
    const { finished } = draw([run]);
    await userEvent.click(await screen.findByRole('button', { name: 'Finish' }));
    await waitFor(() => {
      expect(finished).toEqual([7]);
    });
  });
});

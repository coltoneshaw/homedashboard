import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderModule } from '@/test/renderUi';
import type { FitnessWorkoutDetail, FitnessWorkoutEdit } from '@/lib/wire';
import type { Stubs } from '@/test/stubApi';
import { fitnessLift, fitnessSet } from '@/test/wireFixtures';
import { bareWorkout, fitnessWeek, fitnessWorkout, fitnessWorkoutDetail } from './fitnessFixtures';
import { fitnessModule } from './module';

const lift: FitnessWorkoutDetail = fitnessWorkoutDetail({
  workout: bareWorkout({
    id: 11,
    personId: 1,
    day: '2026-12-14',
    kind: 'lift',
    title: 'Workout A',
    liftCount: 2,
    tenthsLifted: 102_500,
    note: '',
    isFromStrava: false,
    countsTowardPlan: false,
    regularId: 4,
  }),
  splits: [],
  lifts: [
    fitnessLift({
      name: 'Squat',
      sets: Array.from({ length: 5 }, () => ({ reps: 5, tenths: 2450 })),
    }),
    fitnessLift({
      name: 'Plank',
      sets: [fitnessSet({ seconds: 60, tenths: 0 }), fitnessSet({ seconds: 45, tenths: 0 })],
    }),
  ],
});

function draw(detail: FitnessWorkoutDetail, api: Stubs = {}, who: 'parent' | 'kid' = 'parent') {
  return renderModule(fitnessModule, {
    at: `/fitness?sheet=fitness.workout&subject=${String(detail.workout.id)}`,
    who,
    api: {
      'GET /fitness/week': () => fitnessWeek(),
      'GET /fitness/workouts/{id}': () => detail,
      ...api,
    },
  });
}

const yoga = (doesCount: boolean): FitnessWorkoutDetail =>
  fitnessWorkoutDetail({
    workout: fitnessWorkout({
      id: 12,
      personId: 1,
      day: '2026-12-14',
      kind: 'other',
      title: 'Yoga',
      minutes: 45,
      note: '',
      isFromStrava: false,
      countsTowardPlan: doesCount,
    }),
    splits: [],
    lifts: [],
  });

describe('WorkoutSheet', () => {
  it.each([
    { name: 'standing in for the plan', counts: true },
    { name: 'on its own', counts: false },
  ])('draws another kind of session $name with its minutes', async ({ counts }) => {
    draw(yoga(counts));
    expect(await screen.findByText('45 min')).toBeVisible();
    expect(screen.queryByText('Counts toward the plan') !== null).toBe(counts);
  });

  it('opens a session from the log', async () => {
    renderModule(fitnessModule, {
      at: '/fitness',
      api: {
        'GET /fitness/week': () => fitnessWeek(),
        'GET /fitness/workouts/{id}': () => lift,
      },
    });
    const log = await screen.findByRole('list', { name: "This week's workouts" });
    await userEvent.click(within(log).getByRole('button', { name: 'Workout A, Monday' }));
    expect(await screen.findByText('5 x 5 at 245 lb')).toBeVisible();
  });

  it.each([
    {
      name: 'a run',
      detail: fitnessWorkoutDetail(),
      shows: ['3.20 mi', '28:36', '8:56 /mi', 'Mile 2', 'Fastest', 'Slowest', 'Felt easy'],
    },
    {
      name: 'a lift',
      detail: lift,
      shows: [
        'Squat',
        '5 x 5 at 245 lb',
        'Set 1',
        'Set 2',
        '60 s, body weight',
        '45 s, body weight',
        '10,250 lb lifted',
      ],
    },
  ])('draws $name as sent', async ({ detail, shows }) => {
    draw(detail);
    for (const words of shows) expect(await screen.findByText(words)).toBeVisible();
  });

  it('saves the name and note and sends the rest of the session as it was', async () => {
    let sent: FitnessWorkoutEdit | undefined;
    draw(lift, {
      'PUT /fitness/workouts/{id}': ({ body }) => {
        sent = body;
        return lift;
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit' });
    const name = within(dialog).getByRole('textbox', { name: 'Name' });
    await userEvent.clear(name);
    await userEvent.type(name, 'Heavy day');
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Note' }), 'Knee fine');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual({
        day: '2026-12-14',
        title: 'Heavy day',
        note: 'Knee fine',
        countsTowardPlan: false,
        lifts: lift.lifts,
        regularId: 4,
      });
    });
  });

  it('keeps a Strava workout name as Strava sent it and shows the refusal in the form', async () => {
    const strava = fitnessWorkoutDetail({
      workout: fitnessWorkout({ id: 13, title: 'Morning Run', isFromStrava: true }),
    });
    let sent: FitnessWorkoutEdit | undefined;
    draw(strava, {
      'PUT /fitness/workouts/{id}': ({ body }) => {
        sent = body;
        return refuse(422, 'Strava keeps the day, name, distance and time of a workout it read.');
      },
    });
    expect(await screen.findByText('From Strava')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit' });
    expect(within(dialog).queryByRole('textbox', { name: 'Name' })).toBeNull();
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Note' }), 'Cold');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(
      await within(dialog).findByText(
        'Strava keeps the day, name, distance and time of a workout it read.',
      ),
    ).toBeVisible();
    expect(sent).toMatchObject({
      title: 'Morning Run',
      hundredthMiles: 320,
      seconds: 1716,
      note: 'Cold',
    });
  });

  it.each([
    { name: 'removes and closes', refusal: undefined },
    {
      name: 'shows a refusal in the question and keeps the sheet',
      refusal: 'Only a parent can remove a workout.',
    },
  ])('asks before it removes, then $name', async ({ refusal }) => {
    let removed = 0;
    draw(lift, {
      'DELETE /fitness/workouts/{id}': ({ path }) => {
        removed = Number(path['id']);
        return refusal === undefined ? undefined : refuse(403, refusal);
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove' }));
    const ask = await screen.findByRole('dialog', { name: 'Remove Workout A?' });
    await userEvent.click(within(ask).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(removed).toBe(11);
    });
    if (refusal === undefined) {
      await waitFor(() => {
        expect(screen.queryByText('5 x 5 at 245 lb')).toBeNull();
      });
    } else {
      expect(await within(ask).findByText(refusal)).toBeVisible();
      expect(screen.getByText('5 x 5 at 245 lb')).toBeInTheDocument();
    }
  });

  it('shows nothing of a session the reader is not sent', async () => {
    draw(lift, { 'GET /fitness/workouts/{id}': () => refuse(404, 'Not found') }, 'kid');
    expect(await screen.findByText('Not shown here')).toBeVisible();
    expect(screen.queryByText('Not found')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Edit' })).toBeNull();
  });

  it('gives a kid the session and no way to change it', async () => {
    draw(lift, {}, 'kid');
    expect(await screen.findByText('5 x 5 at 245 lb')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Edit' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Remove' })).toBeNull();
  });
});

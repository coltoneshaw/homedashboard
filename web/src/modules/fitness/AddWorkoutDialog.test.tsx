import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { FitnessNext, FitnessWorkoutInput } from '@/lib/wire';
import { refuse, renderModule } from '@/test/renderUi';
import { fitnessNext, fitnessNextLift, fitnessStrengthList } from '@/test/wireFixtures';
import { fitnessWeek, fitnessWorkoutDetail } from './fitnessFixtures';
import { fitnessModule } from './module';

const notPlanned = (kind: 'lift' | 'run'): FitnessNext =>
  fitnessNext({
    personId: 1,
    day: '2026-12-14',
    kind,
    isPlanned: false,
    lifts: [],
  });

const workoutA: FitnessNext = fitnessNext({
  personId: 1,
  day: '2026-12-14',
  kind: 'lift',
  isPlanned: true,
  regularId: 4,
  name: 'Workout A',
  lifts: [
    fitnessNextLift({
      exercise: 'Squat',
      sets: 5,
      reps: 5,
      tenths: 2500,
      stepTenths: 50,
      lastTenths: 2450,
      isAsPlanned: true,
      warmups: 0,
    }),
    fitnessNextLift({
      exercise: 'Plank',
      sets: 3,
      seconds: 45,
      tenths: 0,
      stepTenths: 0,
      isAsPlanned: true,
      warmups: 0,
    }),
  ],
});

const longRun: FitnessNext = fitnessNext({
  personId: 1,
  day: '2026-12-14',
  kind: 'run',
  isPlanned: true,
  regularId: 6,
  name: 'Long run',
  plannedHundredthMiles: 600,
  lifts: [],
});

function draw(answer?: string, next: (kind: 'lift' | 'run') => FitnessNext = notPlanned) {
  const sent: FitnessWorkoutInput[] = [];
  renderModule(fitnessModule, {
    at: '/fitness',
    api: {
      'GET /fitness/week': () => fitnessWeek(),
      'GET /fitness/strength': () => fitnessStrengthList({ lifts: [], isKept: false }),
      'GET /fitness/next': ({ query }) => next(query.get('kind') === 'run' ? 'run' : 'lift'),
      'POST /fitness/workouts': ({ body }) => {
        sent.push(body);
        return answer === undefined ? fitnessWorkoutDetail() : refuse(422, answer);
      },
    },
  });
  return sent;
}

async function openAdd(name: 'Add lift' | 'Add run') {
  await userEvent.click(await screen.findByRole('button', { name }));
  return screen.findByRole('dialog', { name: new RegExp(`^${name} for `) });
}

describe('AddWorkoutDialog', () => {
  it('logs a run with its distance and time, and shows the pace as it is typed', async () => {
    const sent = draw();
    const dialog = await openAdd('Add run');
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Distance' }), '3');
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Time' }), '27:10');
    expect(within(dialog).getByText('9:03 /mi')).toBeVisible();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { personId: 1, day: '2026-12-14', kind: 'run', hundredthMiles: 300, seconds: 1630 },
      ]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
  });

  it('logs a lift as the same sets each time', async () => {
    const sent = draw();
    const dialog = await openAdd('Add lift');
    const row = within(within(dialog).getByRole('group', { name: 'Lift 1' }));
    await userEvent.type(row.getByRole('combobox', { name: 'Lift' }), 'Squat');
    await userEvent.type(row.getByRole('textbox', { name: 'Sets' }), '3');
    await userEvent.type(row.getByRole('textbox', { name: 'Reps' }), '5');
    await userEvent.type(row.getByRole('textbox', { name: 'Weight' }), '245');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([
        {
          personId: 1,
          day: '2026-12-14',
          kind: 'lift',
          lifts: [
            {
              name: 'Squat',
              sets: Array.from({ length: 3 }, () => ({ reps: 5, tenths: 2450 })),
            },
          ],
        },
      ]);
    });
  });

  it('switches between lift and run in the one form', async () => {
    draw();
    const dialog = await openAdd('Add lift');
    await userEvent.click(within(dialog).getByText('Run'));
    expect(await screen.findByRole('dialog', { name: /^Add run for / })).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: 'Distance' })).toBeVisible();
  });

  it.each([
    { name: 'standing in for the plan', counts: true },
    { name: 'on its own', counts: false },
  ])('logs another kind of session $name, with its name and minutes', async ({ counts }) => {
    const sent = draw();
    const dialog = await openAdd('Add lift');
    await userEvent.click(within(dialog).getByText('Other'));
    expect(await screen.findByRole('dialog', { name: /^Add workout for / })).toBeVisible();
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Name' }), 'Yoga');
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Minutes' }), '45');
    if (counts) {
      await userEvent.click(within(dialog).getByRole('switch', { name: 'Counts toward the plan' }));
    }
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([
        {
          personId: 1,
          day: '2026-12-14',
          kind: 'other',
          title: 'Yoga',
          minutes: 45,
          countsTowardPlan: counts,
        },
      ]);
    });
  });

  it('opens a lift filled from the plan, each lift editable, and sends it with its regular workout', async () => {
    const sent = draw(undefined, (kind) => (kind === 'lift' ? workoutA : notPlanned(kind)));
    const dialog = await openAdd('Add lift');
    expect(await within(dialog).findByDisplayValue('Workout A')).toBeVisible();
    expect(within(dialog).queryByText('Nothing planned today')).toBeNull();
    const squat = within(within(dialog).getByRole('group', { name: 'Lift 1' }));
    expect(squat.getByRole('combobox', { name: 'Lift' })).toHaveValue('Squat');
    expect(squat.getByRole('textbox', { name: 'Weight' })).toHaveValue('250');
    const plank = within(within(dialog).getByRole('group', { name: 'Lift 2' }));
    expect(plank.getByRole('textbox', { name: 'Seconds' })).toHaveValue('45');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([
        {
          personId: 1,
          day: '2026-12-14',
          kind: 'lift',
          title: 'Workout A',
          regularId: 4,
          lifts: [
            {
              name: 'Squat',
              sets: Array.from({ length: 5 }, () => ({ reps: 5, tenths: 2500 })),
            },
            {
              name: 'Plank',
              sets: Array.from({ length: 3 }, () => ({ seconds: 45, tenths: 0 })),
            },
          ],
        },
      ]);
    });
  });

  it('opens a run with its planned distance', async () => {
    draw(undefined, (kind) => (kind === 'run' ? longRun : notPlanned(kind)));
    const dialog = await openAdd('Add run');
    expect(await within(dialog).findByDisplayValue('Long run')).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: 'Distance' })).toHaveValue('6');
  });

  it('opens blank and says so when nothing is planned', async () => {
    draw();
    const dialog = await openAdd('Add lift');
    expect(await within(dialog).findByText('Nothing planned today')).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: 'Name' })).toHaveValue('');
  });

  it("shows the server's refusal in the form and keeps it open", async () => {
    draw('The day is in the future.');
    const dialog = await openAdd('Add run');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('The day is in the future.')).toBeVisible();
  });
});

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { session } from '@/test/wireFixtures';
import type { ChoresBoard } from '@/lib/wire';
import { choresModule } from './module';

function shedBox(): HTMLElement {
  const [box] = screen.getAllByRole('checkbox', { name: /Tidy the shed/ });
  if (!box) throw new Error('no shed job on screen');
  return box;
}

function binsBox(): HTMLElement {
  const [box] = screen.getAllByRole('checkbox', { name: /Take out the bins/ });
  if (!box) throw new Error('no bins job on screen');
  return box;
}

describe('ChoresPage', () => {
  it('starts with a tile for each person the server sends', async () => {
    renderModule(choresModule, { at: '/chores', api: choresStubs() });
    expect(await screen.findByRole('heading', { name: 'Jo' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Fi' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Wren' })).toBeVisible();
    expect(screen.queryByText('Sample')).toBeNull();
  });

  it('says so when the chores cannot be loaded', async () => {
    renderModule(choresModule, {
      at: '/chores',
      api: { ...choresStubs(), 'GET /chores': () => refuse(500, 'The chores are down.') },
    });
    expect(await screen.findByText('Could not load the chores')).toBeVisible();
  });
});

describe('the person tile on the Chores page', () => {
  it.each([
    ['Jo', ['Feed the cat', 'Take out the bins', 'Water the plants'], '1st · 6 ★'],
    ['Fi', ['Feed the cat'], undefined],
  ])(
    "lists %s's jobs and shows the place only when the server sends it",
    async (name, jobs, place) => {
      renderModule(choresModule, { at: '/chores', api: choresStubs() });
      await screen.findByRole('heading', { name });
      for (const job of jobs) {
        expect(screen.getAllByRole('checkbox', { name: new RegExp(job) }).length).toBeGreaterThan(
          0,
        );
      }
      if (place) expect(screen.getAllByText(place).length).toBeGreaterThan(0);
    },
  );

  it.each([
    { who: 'kid', pick: false, hasPersonId: false },
    { who: 'parent', pick: false, hasPersonId: true },
    { who: 'wall', pick: true, hasPersonId: false },
  ] as const)(
    'ticks a job of Fi\'s as $who, asking "Who is it?" only when nobody is here',
    async ({ who, pick, hasPersonId }) => {
      const stubs = choresStubs();
      const sent: string[] = [];
      let body: unknown;
      renderModule(choresModule, {
        at: '/chores',
        who,
        ...(who === 'kid' && { personId: 3 }),
        api: {
          ...stubs,
          'POST /session/face': () => {
            sent.push('face');
            return session({ kind: 'pin', personId: 3, role: 'kid' });
          },
          'PUT /chores/jobs/{id}/done': (request) => {
            sent.push(`tick ${request.path['id'] ?? ''}`);
            body = request.body;
            return stubs['PUT /chores/jobs/{id}/done']?.(request) as never;
          },
        },
      });
      await screen.findByRole('heading', { name: 'Fi' });
      await userEvent.click(shedBox());
      if (pick) {
        expect(await screen.findByText('Who is it?')).toBeVisible();
        expect(sent).toEqual([]);
        await userEvent.click(
          within(screen.getByRole('dialog', { name: 'Who is it?' })).getByRole('button', {
            name: /Fi/,
          }),
        );
      }
      await waitFor(() => {
        expect(sent.at(-1)).toBe('tick 12');
      });
      expect(sent).toEqual(pick ? ['face', 'tick 12'] : ['tick 12']);
      if (hasPersonId) expect(body).toEqual({ personId: 3 });
      else expect(body).not.toHaveProperty('personId');
    },
  );

  it('unticks a job that is done', async () => {
    const stubs = choresStubs();
    let unticked: string | undefined;
    renderModule(choresModule, {
      at: '/chores',
      who: 'parent',
      api: {
        ...stubs,
        'GET /chores': (request) => {
          const board = stubs['GET /chores']?.(request) as ChoresBoard;
          return {
            ...board,
            people: board.people.map((each) => ({
              ...each,
              jobs: each.jobs.map((job) => (job.id === 12 ? { ...job, isDone: true } : job)),
            })),
          };
        },
        'DELETE /chores/jobs/{id}/done': (request) => {
          unticked = request.path['id'];
          return stubs['DELETE /chores/jobs/{id}/done']?.(request) as never;
        },
      },
    });
    await screen.findByRole('heading', { name: 'Fi' });
    const box = shedBox();
    expect(box).toBeChecked();
    await userEvent.click(box);
    await waitFor(() => {
      expect(unticked).toBe('12');
    });
  });

  it("shows the server's refusal when a kid ticks a sibling's job", async () => {
    renderModule(choresModule, {
      at: '/chores',
      who: 'kid',
      personId: 3,
      api: {
        ...choresStubs(),
        'PUT /chores/jobs/{id}/done': () => refuse(403, "Those are Jo's jobs."),
      },
    });
    await screen.findByRole('heading', { name: 'Jo' });
    await userEvent.click(binsBox());
    expect(await screen.findByText("Those are Jo's jobs.")).toBeVisible();
  });
});

import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { choresModule } from './module';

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

  it('ticks a job as whoever is signed in', async () => {
    const stubs = choresStubs();
    let ticked: number | undefined;
    renderModule(choresModule, {
      at: '/chores',
      who: 'kid',
      personId: 3,
      api: {
        ...stubs,
        'PUT /chores/jobs/{id}/done': (request) => {
          ticked = Number(request.path['id']);
          return stubs['PUT /chores/jobs/{id}/done']?.(request) as never;
        },
      },
    });
    await screen.findByRole('heading', { name: 'Fi' });
    await userEvent.click(binsBox());
    await waitFor(() => {
      expect(ticked).toBe(11);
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

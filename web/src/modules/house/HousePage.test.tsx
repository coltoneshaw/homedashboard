import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule, renderUi, refuse, stubApi } from '@/test/renderUi';
import { house, houseDoor, houseLight, houseScene, houseSpeaker } from '@/test/wireFixtures';
import type { House } from '@/lib/wire';
import type { Stubs } from '@/test/stubApi';
import { HousePage } from './HousePage';
import { houseModule } from './module';

function drawWith(api: Stubs = {}) {
  return renderModule(houseModule, {
    at: '/house',
    api: { 'GET /house': () => house(), ...api },
  });
}

function draw(answer: () => House | Response) {
  return drawWith({ 'GET /house': answer });
}

describe('HousePage', () => {
  it('draws the house the server sent', async () => {
    drawWith();
    expect(await screen.findByText('1 of 3 on')).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Kitchen lights' })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'Porch lights' })).not.toBeChecked();
    expect(screen.getByText('Jingle Bell Rock')).toBeVisible();
    expect(screen.getByText('Driveway')).toBeVisible();
    expect(screen.getByText('Front door')).toBeVisible();
    expect(screen.getByText('All good')).toBeVisible();
    expect(screen.getByText('67° inside')).toBeVisible();
  });

  it('says Home Assistant is not connected, in every tile, and draws nothing of a house', async () => {
    draw(() => house({ isConnected: false, lights: [], scenes: [], speakers: [], cameras: [] }));
    const notices = await screen.findAllByText('Home Assistant is not connected');
    expect(notices.length).toBeGreaterThan(1);
    expect(screen.queryByRole('switch')).toBeNull();
    expect(screen.queryByText('Front door')).toBeNull();
  });

  it('shows an error when the house cannot be read', async () => {
    draw(() => refuse(500, 'The server failed.'));
    const alerts = await screen.findAllByRole('alert');
    expect(alerts.length).toBeGreaterThan(0);
  });

  it('waits while the house loads', () => {
    draw(() => new Promise<House>(() => undefined) as unknown as House);
    expect(screen.getAllByRole('status').length).toBeGreaterThan(0);
  });

  it.each([
    {
      name: 'a room',
      control: () => screen.getByRole('switch', { name: 'Kitchen lights' }),
      route: 'PUT /house/rooms/{id}/lights',
      path: 'kitchen',
      body: { isOn: false },
    },
    {
      name: 'a scene',
      control: () => screen.getByRole('button', { name: 'Movie night' }),
      route: 'POST /house/scenes/{id}/run',
      path: 'scene.movie',
      body: undefined,
    },
    {
      name: 'a speaker',
      control: () => screen.getByRole('button', { name: 'Pause Living room' }),
      route: 'PUT /house/speakers/{id}',
      path: 'media_player.living_room',
      body: { isPlaying: false },
    },
    {
      name: 'a door',
      control: () => screen.getByRole('button', { name: 'Unlock Front door' }),
      route: 'PUT /house/doors/{id}',
      path: 'lock.front_door',
      body: { isLocked: false },
    },
    {
      name: 'the garage',
      control: () => screen.getByRole('button', { name: 'Open the garage' }),
      route: 'PUT /house/garage',
      path: undefined,
      body: { isOpen: true },
    },
    {
      name: 'the heat',
      control: () => screen.getByRole('button', { name: 'Warmer' }),
      route: 'PUT /house/thermostat',
      path: undefined,
      body: { target: 69 },
    },
  ] as const)('sends a tap on $name to its route', async ({ control, route, path, body }) => {
    const sent: { id: string | undefined; body: unknown }[] = [];
    drawWith({
      [route]: (asked: { path: Readonly<Record<string, string>>; body: unknown }) => {
        sent.push({ id: asked.path['id'], body: asked.body });
        return house();
      },
    });
    await userEvent.click(await waitFor(control));
    await waitFor(() => {
      expect(sent).toEqual([{ id: path, body }]);
    });
  });

  it('takes the answer as the house: a light is on only when the server says so', async () => {
    let isOn = false;
    drawWith({
      'GET /house': () => house({ lights: [houseLight({ isOn })] }),
      'PUT /house/rooms/{id}/lights': () => {
        isOn = true;
        return house({ lights: [houseLight({ isOn })] });
      },
    });
    const kitchen = await screen.findByRole('switch', { name: 'Kitchen lights' });
    expect(kitchen).not.toBeChecked();
    await userEvent.click(kitchen);
    await waitFor(() => {
      expect(screen.getByRole('switch', { name: 'Kitchen lights' })).toBeChecked();
    });
  });

  it('holds a tile controls while a change is on its way, so a second tap sends nothing', async () => {
    let calls = 0;
    drawWith({
      'POST /house/scenes/{id}/run': () => {
        calls += 1;
        // Held back a moment, as a house that is slow to answer.
        return new Promise<House>((resolve) => {
          setTimeout(() => {
            resolve(house());
          }, 150);
        });
      },
    });
    const scene = await screen.findByRole('button', { name: 'Movie night' });
    await userEvent.click(scene);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Movie night' })).toBeDisabled();
    });
    await userEvent.click(screen.getByRole('button', { name: 'Movie night' }));
    expect(calls).toBe(1);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Movie night' })).toBeEnabled();
    });
  });

  it.each(['Home Assistant is not set up yet.', 'Home Assistant did not answer.'])(
    'says "%s" when the house refused a change, and changes nothing',
    async (sentence) => {
      drawWith({
        'PUT /house/rooms/{id}/lights': () => refuse(409, sentence),
      });
      await userEvent.click(await screen.findByRole('switch', { name: 'Kitchen lights' }));
      const said = await screen.findAllByText(sentence);
      expect(said.length).toBeGreaterThan(0);
      expect(screen.getByRole('switch', { name: 'Kitchen lights' })).toBeChecked();
    },
  );

  it("marks what asks for a parent's PIN, and nothing that does not", async () => {
    draw(() =>
      house({
        scenes: [
          houseScene(),
          houseScene({ id: 'scene.bedtime', name: 'Bedtime', needsPin: true }),
        ],
        speakers: [houseSpeaker()],
      }),
    );
    const bedtime = await screen.findByRole('button', { name: /Bedtime/ });
    expect(within(bedtime).getByLabelText("Needs a parent's PIN")).toBeVisible();
    const movie = screen.getByRole('button', { name: /Movie night/ });
    expect(within(movie).queryByLabelText("Needs a parent's PIN")).toBeNull();
    // Bedtime, the front door, the garage and the heat: and no light or speaker.
    expect(screen.getAllByLabelText("Needs a parent's PIN")).toHaveLength(4);
  });

  it('shows what is not right: an unlocked door, the garage open, a light left on, the washer', async () => {
    draw(() =>
      house({
        signals: {
          ...house().signals,
          doors: [houseDoor({ isLocked: false })],
          garage: { id: 'cover.garage', isOpen: true, needsPin: true },
          lightsLeftOn: 2,
        },
        laundry: { isWasherWaiting: true, isDryerRunning: true, minutesLeft: 25 },
        bins: { areOut: true },
      }),
    );
    expect(await screen.findByText('4 need a look')).toBeVisible();
    expect(screen.getByText('Unlocked')).toBeVisible();
    expect(screen.getByText('Open')).toBeVisible();
    expect(screen.getByText('2 on')).toBeVisible();
    expect(screen.getByText('Running. 25 minutes left')).toBeVisible();
    expect(screen.getByText('Out at the curb')).toBeVisible();
    // The wash and the bins are only read here.
    expect(screen.queryByRole('button', { name: /moved it|are out/i })).toBeNull();
  });

  it('leaves out a part the reader may not see, and says there is more for the parents', async () => {
    const { laundry: _laundry, bins: _bins, ...rest } = house();
    draw(() => ({
      ...rest,
      isMoreForParents: true,
      signals: { doors: [], lightsLeftOn: 0 },
    }));
    const more = await screen.findAllByText(/More for parents/);
    expect(more.length).toBeGreaterThan(0);
    for (const gone of ['Front door', 'Garage', 'Washer', 'Dryer', 'Bins day']) {
      expect(screen.queryByText(gone)).toBeNull();
    }
  });

  it('stops the heat at the limits the server sent', async () => {
    const base = house();
    drawWith({
      'GET /house': () =>
        house({
          signals: {
            ...base.signals,
            thermostat: {
              id: 'climate.house',
              current: 70,
              target: 90,
              min: 50,
              max: 90,
              needsPin: false,
            },
          },
        }),
    });
    expect(await screen.findByRole('button', { name: 'Warmer' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Cooler' })).toBeEnabled();
  });

  it('opens the lights full screen to switch one light', async () => {
    let sentId = '';
    drawWith({
      'PUT /house/lights/{id}': (asked: { path: Readonly<Record<string, string>> }) => {
        sentId = asked.path['id'] ?? '';
        return house();
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Lights full screen' }));
    const sheet = await screen.findByRole('dialog', { name: /Lights/ });
    await userEvent.click(within(sheet).getByRole('switch', { name: 'Porch: Porch' }));
    await waitFor(() => {
      expect(sentId).toBe('light.porch');
    });
  });

  it('carries what is up for a tile as its count, and nothing from a module that is off', async () => {
    const notice = {
      subject: '',
      kind: 'standing',
      level: 'attention',
      detail: '',
      createdAt: '2026-12-14T08:00:00Z',
    } as const;
    stubApi({
      'GET /house': () => house(),
      'GET /modules': () => ({ modules: [] }),
      'GET /notices': () => ({
        notices: [
          { ...notice, id: 1, type: 'house.doorbell', module: 'house', title: 'Bell', count: 2 },
          { ...notice, id: 2, type: 'house.garage', module: 'house', title: 'Garage', count: 1 },
          { ...notice, id: 3, type: 'garden.gnome', module: 'garden', title: 'Gnome', count: 9 },
        ],
      }),
    });
    renderUi(<HousePage />, { route: '/house' });
    expect(await screen.findByText('2 to do')).toBeInTheDocument();
    expect(screen.getByText('1 to do')).toBeInTheDocument();
    // The dock adds up the house's own, and a module nobody has says nothing.
    expect(screen.getByRole('link', { name: /House/ })).toHaveTextContent('3 to look at');
    expect(screen.queryByText(/9 to/)).not.toBeInTheDocument();
  });
});

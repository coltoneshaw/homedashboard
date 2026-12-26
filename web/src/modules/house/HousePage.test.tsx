import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderModule, renderUi, refuse, stubApi } from '@/test/renderUi';
import {
  house,
  houseDoor,
  houseLight,
  houseScene,
  houseSpeaker,
  moduleList,
} from '@/test/wireFixtures';
import type { House } from '@/lib/wire';
import type { Stubs } from '@/test/stubApi';
import { HousePage } from './HousePage';
import {
  AroundTile,
  CamerasTile,
  LightsSheet,
  LightsTile,
  ScenesTile,
  SpeakersTile,
} from './HouseTiles';
import { houseModule } from './module';

type Who = 'parent' | 'kid' | 'wall';

/**
An answer the test holds back until it says so.
*/
function deferred<Value>() {
  const held: { resolve?: (value: Value) => void } = {};
  const promise = new Promise<Value>((done) => {
    held.resolve = done;
  });
  return { promise, held };
}

/**
A picture as the server sends one.
*/
function aPicture(type = 'image/jpeg') {
  return new Blob([new Uint8Array([1, 2, 3])], { type });
}

function drawWith(api: Stubs = {}) {
  return renderModule(houseModule, {
    at: '/house',
    api: {
      'GET /house': () => house(),
      'GET /house/cameras/{id}/snapshot': () => aPicture(),
      ...api,
    },
  });
}

function draw(answer: () => House | Response) {
  return drawWith({ 'GET /house': answer });
}

// jsdom draws no pictures and has no object addresses for their bytes.
beforeEach(() => {
  URL.createObjectURL = () => 'blob:picture';
  URL.revokeObjectURL = () => undefined;
});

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

  it('draws a light as on only once the server says so', async () => {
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
    const slow = deferred<House>();
    drawWith({
      'POST /house/scenes/{id}/run': () => {
        calls += 1;
        return slow.promise;
      },
    });
    const scene = await screen.findByRole('button', { name: 'Movie night' });
    await userEvent.click(scene);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Movie night' })).toBeDisabled();
    });
    await userEvent.click(screen.getByRole('button', { name: 'Movie night' }));
    expect(calls).toBe(1);
    slow.held.resolve?.(house());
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
      'GET /modules': () => moduleList(),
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

const isShown = (text: string) =>
  screen.queryByText(text) !== null || screen.queryByRole('switch', { name: text }) !== null;

/**
A house with no part shown: every list empty, nothing around it.
*/
function emptied(isMoreForParents: boolean): House {
  const { laundry: _laundry, bins: _bins, ...rest } = house();
  return {
    ...rest,
    lights: [],
    scenes: [],
    speakers: [],
    cameras: [],
    signals: { doors: [], lightsLeftOn: 0 },
    isMoreForParents,
  };
}

function openLights(answer: () => House | Response | Promise<House>) {
  stubApi({ 'GET /house': answer });
  renderUi(<LightsSheet subject="all" onClose={() => undefined} />, { route: '/house' });
}

/**
The server's side of the door: a parent signed in by PIN needs none; anyone
else is told `parent_needed` until the write carries a parent's PIN.
*/
function serveDoor(who: Who) {
  const sent: (string | null)[] = [];
  let isUnlocked = false;
  renderModule(houseModule, {
    at: '/house',
    who,
    api: {
      'GET /house': () => (isUnlocked ? unlocked() : locked()),
      'PUT /house/doors/{id}': ({ headers }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.push(pin);
        if (pin === null && who !== 'parent') {
          return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
        }
        if (pin !== null && pin !== PIN) return refuse(403, 'That PIN is not right.');
        isUnlocked = true;
        return unlocked();
      },
    },
  });
  return sent;
}

describe('what a reader is not shown', () => {
  const parts = {
    lights: (shown: House): House => ({ ...shown, lights: [] }),
    scenes: (shown: House): House => ({ ...shown, scenes: [] }),
    speakers: (shown: House): House => ({ ...shown, speakers: [] }),
    cameras: (shown: House): House => ({ ...shown, cameras: [] }),
    doors: (shown: House): House => ({ ...shown, signals: { ...shown.signals, doors: [] } }),
    garage: (shown: House): House => {
      const { garage: _garage, ...rest } = shown.signals;
      return { ...shown, signals: rest };
    },
    thermostat: (shown: House): House => {
      const { thermostat: _thermostat, ...rest } = shown.signals;
      return { ...shown, signals: rest };
    },
    laundry: (shown: House): House => {
      const { laundry: _laundry, ...rest } = shown;
      return rest;
    },
    bins: (shown: House): House => {
      const { bins: _bins, ...rest } = shown;
      return rest;
    },
  };
  const absent = [
    { part: 'lights', gone: 'Kitchen lights' },
    { part: 'scenes', gone: 'Movie night' },
    { part: 'speakers', gone: 'Jingle Bell Rock' },
    { part: 'cameras', gone: 'Driveway' },
    { part: 'doors', gone: 'Front door' },
    { part: 'garage', gone: 'Garage' },
    { part: 'thermostat', gone: '67° inside' },
    { part: 'laundry', gone: 'Washer' },
    { part: 'bins', gone: 'Bins day' },
  ] as const;

  it.each(absent)('draws nothing of the $part, and the rest as it was', async ({ part, gone }) => {
    draw(() => parts[part](house()));
    await waitFor(() => {
      expect(screen.queryAllByText('Loading')).toHaveLength(0);
    });
    expect(isShown(gone)).toBe(false);
    const others = absent.filter((each) => each.part !== part);
    for (const other of others) {
      expect(isShown(other.gone), `${other.part} is still drawn`).toBe(true);
    }
  });

  it('says a tile has nothing, in words, when the house has nothing for it', async () => {
    draw(() => emptied(false));
    for (const title of [
      'No lights',
      'No scenes',
      'No speakers',
      'No cameras',
      'Nothing to show',
    ]) {
      expect(await screen.findByText(title)).toBeVisible();
    }
  });

  it.each([
    { name: 'Lights', Tile: LightsTile, empty: 'No lights' },
    { name: 'Scenes', Tile: ScenesTile, empty: 'No scenes' },
    { name: 'Speakers', Tile: SpeakersTile, empty: 'No speakers' },
    { name: 'Cameras', Tile: CamerasTile, empty: 'No cameras' },
    { name: 'Around the house', Tile: AroundTile, empty: 'Nothing to show' },
  ])(
    '$name: a tile left empty for this reader says there is more for the parents',
    async ({ Tile, empty }) => {
      stubApi({ 'GET /house': () => emptied(true) });
      renderUi(<Tile />, { route: '/house' });
      expect(await screen.findByText(/More for parents/)).toBeVisible();
      expect(screen.queryByText(empty)).toBeNull();
    },
  );
});

describe('a read that fails', () => {
  it('says nothing about the house from an older read above the error', async () => {
    let reads = 0;
    drawWith({
      'GET /house': () => {
        reads += 1;
        return reads === 1 ? house() : refuse(500, 'The server failed.');
      },
      'PUT /house/rooms/{id}/lights': () => refuse(409, 'Home Assistant did not answer.'),
    });
    expect(await screen.findByText('All good')).toBeVisible();
    await userEvent.click(await screen.findByRole('switch', { name: 'Kitchen lights' }));
    await waitFor(() => {
      expect(reads).toBeGreaterThan(1);
    });
    await waitFor(() => {
      expect(screen.queryByText('All good')).toBeNull();
    });
    expect(screen.queryByText('1 of 3 on')).toBeNull();
  });
});

describe('the lights sheet', () => {
  it('says it is not connected, and never "0 of 0 on"', async () => {
    openLights(() => house({ isConnected: false, lights: [] }));
    expect(await screen.findByText('Home Assistant is not connected')).toBeVisible();
    expect(screen.queryByText(/of \d+ on/)).toBeNull();
  });

  it('waits and says nothing of the count while the house loads', () => {
    openLights(() => new Promise<House>(() => undefined));
    expect(screen.getByRole('dialog', { name: /Lights/ })).toBeVisible();
    expect(screen.queryByText(/of \d+ on/)).toBeNull();
  });

  it('shows the error when the house cannot be read', async () => {
    openLights(() => refuse(500, 'The server failed.'));
    expect(await screen.findByRole('alert')).toBeVisible();
  });
});

const PIN = '1234';
const locked = () => house();
const unlocked = () =>
  house({ signals: { ...house().signals, doors: [houseDoor({ isLocked: false })] } });
async function tap(pin: string) {
  const pad = within(await screen.findByRole('dialog', { name: "Parent's PIN" }));
  for (const digit of pin) await userEvent.click(pad.getByRole('button', { name: digit }));
  await userEvent.click(pad.getByRole('button', { name: 'OK' }));
}

describe("a change that needs a parent's PIN", () => {
  it('asks a parent signed in by PIN for nothing', async () => {
    const sent = serveDoor('parent');
    await userEvent.click(await screen.findByRole('button', { name: 'Unlock Front door' }));
    expect(await screen.findByText('Unlocked')).toBeVisible();
    expect(sent).toEqual([null]);
  });

  it.each(['kid', 'wall'] as const)(
    'on %s: asks for the PIN, sends the write again with it, and draws the server answer',
    async (who) => {
      const sent = serveDoor(who);
      await userEvent.click(await screen.findByRole('button', { name: 'Unlock Front door' }));
      await tap(PIN);
      expect(await screen.findByText('Unlocked')).toBeVisible();
      expect(sent).toEqual([null, PIN]);
    },
  );

  it('leaves the door as the server said when nobody taps a PIN', async () => {
    const sent = serveDoor('wall');
    await userEvent.click(await screen.findByRole('button', { name: 'Unlock Front door' }));
    await screen.findByRole('dialog', { name: "Parent's PIN" });
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
    });
    expect(screen.getByText('Locked')).toBeVisible();
    expect(sent).toEqual([null]);
  });

  it("shows the server's sentence for a wrong PIN, and the door stays locked", async () => {
    serveDoor('wall');
    await userEvent.click(await screen.findByRole('button', { name: 'Unlock Front door' }));
    await tap('9999');
    const said = await screen.findAllByText('That PIN is not right.');
    expect(said.length).toBeGreaterThan(0);
    expect(screen.getByText('Locked')).toBeVisible();
  });
});

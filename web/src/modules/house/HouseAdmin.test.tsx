import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { house, houseThing } from '@/test/wireFixtures';
import { defineModule, Page } from '@/shared/board';
import { refuse, renderAdmin, renderModule } from '@/test/renderUi';
import { HouseAdmin } from './HouseAdmin';
import { houseModule } from './module';

const things = () => [
  houseThing(),
  houseThing({ id: 'lock.front_door', name: 'Front door', kind: 'lock', needsPin: true }),
  houseThing({ id: 'scene.old', name: 'Old scene', kind: 'scene', needsPin: true, isGone: true }),
];

const PIN = '1234';

// The section drawn on a screen that has the platform's PIN pad (renderAdmin has none).
const withPad = defineModule({
  id: 'house',
  name: 'House',
  routes: [
    {
      path: '/things',
      Component: () => (
        <Page>
          <HouseAdmin />
        </Page>
      ),
    },
  ],
});

function serveLock() {
  const sent: (string | null)[] = [];
  let isPinOn = true;
  renderModule(withPad, {
    at: '/things',
    api: {
      'GET /house/things': () => ({
        things: [
          houseThing({
            id: 'lock.front_door',
            name: 'Front door',
            kind: 'lock',
            needsPin: isPinOn,
          }),
        ],
      }),
      'PUT /house/things/{id}': ({ headers }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.push(pin);
        if (pin === null) {
          return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
        }
        if (pin !== PIN) return refuse(403, 'That PIN is not right.');
        isPinOn = false;
        return house();
      },
    },
  });
  return sent;
}

async function tap(pin: string) {
  const pad = within(await screen.findByRole('dialog', { name: "A parent's PIN" }));
  for (const digit of pin) await userEvent.click(pad.getByRole('button', { name: digit }));
  await userEvent.click(pad.getByRole('button', { name: 'OK' }));
}

const lock = () => screen.findByRole('switch', { name: 'Needs a PIN: Front door' });

describe('Admin, House', () => {
  it('lists each thing with its kind and whether it needs a PIN, and draws a gone one quiet and fixed', async () => {
    renderAdmin(houseModule, 'things', {
      api: { 'GET /house/things': () => ({ things: things() }) },
    });
    expect(await screen.findByRole('switch', { name: 'Needs a PIN: Ceiling' })).not.toBeChecked();
    expect(screen.getByRole('heading', { name: 'Needs a PIN' })).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Needs a PIN: Front door' })).toBeChecked();
    expect(screen.getByText('Door lock')).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Needs a PIN: Old scene' })).toBeDisabled();
    expect(screen.getByText('Gone from Home Assistant')).toBeVisible();
  });

  it.each([
    { name: 'a light', id: 'light.kitchen_ceiling', label: 'Needs a PIN: Ceiling', needsPin: true },
    {
      name: 'a door lock',
      id: 'lock.front_door',
      label: 'Needs a PIN: Front door',
      needsPin: false,
    },
  ])('marks $name: sends $needsPin for it', async ({ id, label, needsPin }) => {
    const sent: { id: string | undefined; body: unknown }[] = [];
    renderAdmin(houseModule, 'things', {
      api: {
        'GET /house/things': () => ({ things: things() }),
        'PUT /house/things/{id}': ({ path, body }) => {
          sent.push({ id: path['id'], body });
          return house();
        },
      },
    });
    await userEvent.click(await screen.findByRole('switch', { name: label }));
    await waitFor(() => {
      expect(sent).toEqual([{ id, body: { needsPin } }]);
    });
  });

  it("shows the server's sentence beside the thing when a change is refused", async () => {
    renderAdmin(houseModule, 'things', {
      api: {
        'GET /house/things': () => ({ things: things() }),
        'PUT /house/things/{id}': () => refuse(409, 'Home Assistant did not answer.'),
      },
    });
    await userEvent.click(await screen.findByRole('switch', { name: 'Needs a PIN: Ceiling' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Home Assistant did not answer.');
  });

  it('says so when the house has nothing yet', async () => {
    renderAdmin(houseModule, 'things', { api: { 'GET /house/things': () => ({ things: [] }) } });
    expect(await screen.findByText('Nothing from Home Assistant yet')).toBeVisible();
  });

  it('shows the error when the list cannot be read', async () => {
    renderAdmin(houseModule, 'things', {
      api: { 'GET /house/things': () => refuse(403, 'This needs a parent.') },
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('This needs a parent.');
  });

  describe("turning a PIN off, which asks for a parent's PIN", () => {
    it('asks for the PIN, sends the write again with it, and draws the server answer', async () => {
      const sent = serveLock();
      await userEvent.click(await lock());
      await tap(PIN);
      await waitFor(() => {
        expect(screen.getByRole('switch', { name: 'Needs a PIN: Front door' })).not.toBeChecked();
      });
      expect(sent).toEqual([null, PIN]);
    });

    it('says nothing and leaves the switch on when the pad is closed', async () => {
      const sent = serveLock();
      await userEvent.click(await lock());
      await screen.findByRole('dialog', { name: "A parent's PIN" });
      await userEvent.keyboard('{Escape}');
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
      });
      expect(screen.queryByRole('alert')).toBeNull();
      expect(screen.getByRole('switch', { name: 'Needs a PIN: Front door' })).toBeChecked();
      expect(sent).toEqual([null]);
    });

    it("stays on the pad with the server's sentence for a wrong PIN, and the switch stays on", async () => {
      const sent = serveLock();
      await userEvent.click(await lock());
      await tap('9999');
      const said = await screen.findAllByText('That PIN is not right.');
      expect(said.length).toBeGreaterThan(0);
      expect(screen.getByRole('dialog', { name: "A parent's PIN" })).toBeVisible();
      expect(screen.getByRole('switch', { name: 'Needs a PIN: Front door' })).toBeChecked();
      expect(sent).toEqual([null, '9999']);
    });
  });
});

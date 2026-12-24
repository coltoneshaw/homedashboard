import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { HouseThing } from '@/lib/wire';
import { house } from '@/test/wireFixtures';
import { refuse, renderAdmin } from '@/test/renderUi';
import { houseModule } from './module';

/**
A light in the kitchen, as the Admin list has it: it does not ask for a PIN.
*/
function houseThing(overrides: Partial<HouseThing> = {}): HouseThing {
  return {
    id: 'light.kitchen_ceiling',
    name: 'Ceiling',
    kind: 'light',
    room: 'Kitchen',
    needsPin: false,
    isGone: false,
    ...overrides,
  };
}

const things = () => [
  houseThing(),
  houseThing({ id: 'lock.front_door', name: 'Front door', kind: 'lock', needsPin: true }),
  houseThing({ id: 'scene.old', name: 'Old scene', kind: 'scene', needsPin: true, isGone: true }),
];

describe('Admin, House', () => {
  it('lists each thing with its kind and whether it needs a PIN, and draws a gone one quiet and fixed', async () => {
    renderAdmin(houseModule, 'things', {
      api: { 'GET /house/things': () => ({ things: things() }) },
    });
    expect(await screen.findByRole('switch', { name: 'Needs a PIN: Ceiling' })).not.toBeChecked();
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

  it('says so when the house has nothing yet, and when it cannot be read', async () => {
    renderAdmin(houseModule, 'things', { api: { 'GET /house/things': () => ({ things: [] }) } });
    expect(await screen.findByText('Nothing from Home Assistant yet')).toBeVisible();
  });

  it('shows the error when the list cannot be read', async () => {
    renderAdmin(houseModule, 'things', {
      api: { 'GET /house/things': () => refuse(403, 'This needs a parent.') },
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('This needs a parent.');
  });
});

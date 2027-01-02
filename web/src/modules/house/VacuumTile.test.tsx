import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, refuse, stubApi } from '@/test/renderUi';
import { house, houseVacuum } from '@/test/wireFixtures';
import { VacuumTile } from './HouseTiles';

function draw(api: Parameters<typeof stubApi>[0], which = 1) {
  stubApi(api);
  return renderUi(<VacuumTile settings={{ which }} size="1x1" />, { route: '/house' });
}

describe('VacuumTile', () => {
  it('shows the vacuum, and asks the server when Start is tapped', async () => {
    let asked: unknown;
    let now = houseVacuum();
    draw({
      'GET /house': () => house({ vacuums: [now] }),
      'POST /house/vacuums/{id}/run': (call) => {
        asked = { id: call.path['id'], body: call.body };
        now = houseVacuum({ state: 'cleaning' });
        return house({ vacuums: [now] });
      },
    });
    expect(await screen.findByText('Docked')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Start' }));
    expect(await screen.findByText('Cleaning')).toBeInTheDocument();
    expect(asked).toEqual({ id: 'vacuum.robot', body: { action: 'start' } });
  });

  it.each([
    [1, 'Docked'],
    [2, 'Cleaning'],
  ])('card %i shows that vacuum, so two vacuums are two cards', async (which, words) => {
    draw(
      {
        'GET /house': () =>
          house({
            vacuums: [
              houseVacuum(),
              houseVacuum({ id: 'vacuum.second', name: 'Second', state: 'cleaning' }),
            ],
          }),
      },
      which,
    );
    expect(await screen.findByText(words)).toBeInTheDocument();
  });

  it("heads each card with that vacuum's own name", async () => {
    draw(
      {
        'GET /house': () =>
          house({
            vacuums: [houseVacuum(), houseVacuum({ id: 'vacuum.second', name: 'Second' })],
          }),
      },
      2,
    );
    expect(await screen.findByText('Second')).toBeInTheDocument();
  });

  it('says there is no vacuum when the house has none', async () => {
    draw({ 'GET /house': () => house({ vacuums: [] }) });
    expect(await screen.findByText('No vacuum')).toBeInTheDocument();
  });

  it('says Home Assistant is not connected', async () => {
    draw({ 'GET /house': () => house({ isConnected: false, vacuums: [] }) });
    expect(await screen.findByText('Not connected')).toBeInTheDocument();
  });

  it('says what the server said when a tap is refused', async () => {
    draw({
      'GET /house': () => house({ vacuums: [houseVacuum()] }),
      'POST /house/vacuums/{id}/run': () => refuse(409, 'Home Assistant did not answer.'),
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Start' }));
    expect(await screen.findByText('Home Assistant did not answer.')).toBeInTheDocument();
  });

  describe('rooms', () => {
    const rooms = [
      { id: 'kitchen', name: 'Kitchen' },
      { id: 'hall', name: 'Hall' },
    ];

    it('asks the server to clean the picked rooms, then says Cleaning with them', async () => {
      let asked: unknown;
      let now = houseVacuum({ rooms });
      draw({
        'GET /house': () => house({ vacuums: [now] }),
        'POST /house/vacuums/{id}/clean': (call) => {
          asked = { id: call.path['id'], body: call.body };
          now = houseVacuum({ rooms, state: 'cleaning', cleaningRooms: ['Kitchen', 'Hall'] });
          return house({ vacuums: [now] });
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Rooms' }));
      const dialog = await screen.findByRole('dialog');
      await userEvent.click(within(dialog).getByRole('button', { name: 'Kitchen' }));
      await userEvent.click(within(dialog).getByRole('button', { name: 'Hall' }));
      await userEvent.click(within(dialog).getByRole('button', { name: 'Clean 2 rooms' }));
      expect(await screen.findByText('Cleaning')).toBeInTheDocument();
      expect(await screen.findByText('Kitchen and Hall')).toBeInTheDocument();
      expect(asked).toEqual({ id: 'vacuum.robot', body: { roomIds: ['kitchen', 'hall'] } });
    });

    it('says what the server said when the clean is refused', async () => {
      draw({
        'GET /house': () => house({ vacuums: [houseVacuum({ rooms })] }),
        'POST /house/vacuums/{id}/clean': () => refuse(409, 'Home Assistant did not answer.'),
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Rooms' }));
      const dialog = await screen.findByRole('dialog');
      await userEvent.click(within(dialog).getByRole('button', { name: 'Kitchen' }));
      await userEvent.click(within(dialog).getByRole('button', { name: 'Clean 1 room' }));
      expect(await screen.findByText('Home Assistant did not answer.')).toBeInTheDocument();
    });

    it.each([
      [true, 1],
      [false, 0],
    ])(
      'with hasMap %s the pop-out draws %i map pictures above the chips',
      async (hasMap, count) => {
        URL.createObjectURL = () => 'blob:map';
        URL.revokeObjectURL = () => undefined;
        draw({
          'GET /house': () => house({ vacuums: [houseVacuum({ rooms, hasMap })] }),
          'GET /house/vacuums/{id}/map': () => new Blob([new Uint8Array(3)], { type: 'image/png' }),
        });
        await userEvent.click(await screen.findByRole('button', { name: 'Rooms' }));
        const dialog = await screen.findByRole('dialog');
        expect(await within(dialog).findByRole('button', { name: 'Kitchen' })).toBeVisible();
        await waitFor(() => {
          expect(within(dialog).queryAllByRole('img', { name: 'Map: Robot vacuum' })).toHaveLength(
            count,
          );
        });
      },
    );
  });
});

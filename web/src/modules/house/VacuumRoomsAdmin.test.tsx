import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  houseThing,
  houseVacuumMapChoice,
  houseVacuumRoomChoice,
  houseVacuumRooms,
} from '@/test/wireFixtures';
import { renderAdmin } from '@/test/renderUi';
import { houseModule } from './module';

const vacuums = () => ({
  things: [
    houseThing({ id: 'vacuum.robot', name: 'Robot vacuum', kind: 'vacuum' }),
    houseThing({ id: 'vacuum.spare', name: 'Spare vacuum', kind: 'vacuum' }),
    houseThing(),
  ],
});

describe('Admin, vacuum rooms', () => {
  it('ticks rooms for a vacuum that cleans by room, and says so for one that does not', async () => {
    const sent: { id: string | undefined; body: unknown }[] = [];
    renderAdmin(houseModule, 'vacuum-rooms', {
      api: {
        'GET /house/things': () => vacuums(),
        'GET /house/vacuums/{id}/rooms': ({ path }) =>
          houseVacuumRooms(
            path['id'] === 'vacuum.robot'
              ? {
                  rooms: [
                    houseVacuumRoomChoice({ isCleaned: true }),
                    houseVacuumRoomChoice({ id: 'hall', name: 'Hall' }),
                  ],
                }
              : { canCleanRooms: false },
          ),
        'PUT /house/vacuums/{id}/rooms': ({ path, body }) => {
          sent.push({ id: path['id'], body });
          return houseVacuumRooms();
        },
      },
    });
    expect(
      await screen.findByRole('switch', { name: 'Clean Kitchen: Robot vacuum' }),
    ).toBeChecked();
    expect(screen.getByRole('switch', { name: 'Clean Hall: Robot vacuum' })).not.toBeChecked();
    expect(await screen.findByText('It does not clean by room.')).toBeVisible();
    await userEvent.click(screen.getByRole('switch', { name: 'Clean Hall: Robot vacuum' }));
    expect(sent).toEqual([{ id: 'vacuum.robot', body: { roomIds: ['kitchen', 'hall'] } }]);
  });

  it('picks a camera as the map, and takes it away', async () => {
    const sent: string[] = [];
    let now = houseVacuumRooms({ cameras: [houseVacuumMapChoice()] });
    renderAdmin(houseModule, 'vacuum-rooms', {
      api: {
        'GET /house/things': () => ({
          things: [houseThing({ id: 'vacuum.robot', name: 'Robot vacuum', kind: 'vacuum' })],
        }),
        'GET /house/vacuums/{id}/rooms': () => now,
        'PUT /house/vacuums/{id}/map': ({ body }) => {
          sent.push(`put ${body.cameraId}`);
          now = houseVacuumRooms({ cameras: [houseVacuumMapChoice({ isMap: true })] });
          return now;
        },
        'DELETE /house/vacuums/{id}/map': () => {
          sent.push('delete');
          now = houseVacuumRooms({ cameras: [houseVacuumMapChoice()] });
          return now;
        },
      },
    });
    const map = await screen.findByRole('switch', { name: 'Map: Vacuum map: Robot vacuum' });
    await userEvent.click(map);
    await waitFor(() => {
      expect(screen.getByRole('switch', { name: 'Map: Vacuum map: Robot vacuum' })).toBeChecked();
    });
    await userEvent.click(screen.getByRole('switch', { name: 'Map: Vacuum map: Robot vacuum' }));
    await waitFor(() => {
      expect(sent).toEqual(['put camera.vacuum', 'delete']);
    });
  });
});

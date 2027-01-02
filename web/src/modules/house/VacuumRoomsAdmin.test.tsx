import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { houseThing, houseVacuumRoomChoice, houseVacuumRooms } from '@/test/wireFixtures';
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
});

import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Sounds, SoundsInput } from '@/lib/wire';
import { renderAdmin } from '@/test/renderModule';
import { sounds } from '@/test/wireFixtures';
import { calendarModule } from './module';

function serve() {
  const puts: SoundsInput[] = [];
  let held: Sounds = sounds();
  return {
    puts,
    api: {
      'GET /calendar/sounds': () => held,
      'PUT /calendar/sounds': ({ body }: { body: SoundsInput }) => {
        puts.push(body);
        held = sounds({
          ...body,
          calendars: held.calendars.map((feed) => ({
            ...feed,
            ...body.calendars.find((each) => each.feedId === feed.feedId),
          })),
        });
        return held;
      },
    },
  };
}

describe('SoundsAdmin', () => {
  it('shows mute, quiet hours and every calendar', async () => {
    const { api } = serve();
    renderAdmin(calendarModule, 'sounds', { api });
    expect(await screen.findByRole('switch', { name: 'Sounds are on' })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'No sound at night' })).toBeChecked();
    expect(screen.getByLabelText('From')).toHaveValue('21:00');
    expect(screen.getByLabelText('To')).toHaveValue('07:00');
    expect(screen.getByRole('switch', { name: 'Chime for Family' })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'Chime for Haley' })).not.toBeChecked();
    expect(screen.getByRole('button', { name: '10 minutes before, Family' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
  });

  it('saves every calendar with each change', async () => {
    const { api, puts } = serve();
    renderAdmin(calendarModule, 'sounds', { api });
    await userEvent.click(await screen.findByRole('switch', { name: 'Sounds are on' }));
    expect(puts[0]?.muted).toBe(true);
    expect(puts[0]?.calendars).toHaveLength(2);
    await userEvent.click(await screen.findByRole('switch', { name: 'Chime for Haley' }));
    await userEvent.click(screen.getByRole('button', { name: '10 minutes before, Haley' }));
    const last = puts.at(-1);
    expect(last?.calendars).toEqual([
      { feedId: 1, chime: true, minutesBefore: 10 },
      { feedId: 2, chime: true, minutesBefore: 10 },
    ]);
  });
});

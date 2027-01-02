import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { HouseLinkStatus } from '@/lib/wire';
import { renderAdmin } from '@/test/renderUi';
import { houseLinkStatus, houseLinkTokenMade } from '@/test/wireFixtures';
import { houseModule } from './module';

const refusal = (code: 'already_linked' | 'version', at: string, sentence: string) => ({
  code,
  sentence,
  at,
});

const idle = {
  linked: false,
  connectedSince: undefined,
  address: undefined,
  integrationVersion: undefined,
  homeAssistantVersion: undefined,
  things: 0,
};

const states: { name: string; status: HouseLinkStatus; badge: string; shows: string[] }[] = [
  {
    name: 'no token',
    status: houseLinkStatus({ ...idle, hasToken: false, token: undefined }),
    badge: 'Not connected',
    shows: ['Make a token.', 'Make a token'],
  },
  {
    name: 'made, never linked',
    status: houseLinkStatus({ ...idle }),
    badge: 'Not connected',
    shows: ['Waiting for Home Assistant', 'New token', 'Revoke'],
  },
  {
    name: 'linked',
    status: houseLinkStatus(),
    badge: 'Connected',
    shows: ['192.0.2.10', '1.0.0', '2026.12.3', '48'],
  },
  {
    name: 'down',
    status: houseLinkStatus({ ...idle, downSince: '2027-01-02T09:40:00Z' }),
    badge: 'Down',
    shows: ['Down since', 'House shows every thing as unreachable.'],
  },
  {
    name: 'refused',
    status: houseLinkStatus({
      ...idle,
      address: '192.0.2.10',
      downSince: '2027-01-02T09:00:00Z',
      refusal: refusal(
        'version',
        '2027-01-02T09:40:00Z',
        'This wall speaks version 1 of the link.',
      ),
    }),
    badge: 'Refused',
    shows: ['This wall speaks version 1 of the link.', 'Tried'],
  },
  {
    name: 'a second Home Assistant turned away',
    status: houseLinkStatus({
      refusal: refusal(
        'already_linked',
        '2027-01-02T10:00:00Z',
        'Another Home Assistant is already linked.',
      ),
    }),
    badge: 'Connected',
    shows: ['Another Home Assistant tried to link', 'Another Home Assistant is already linked.'],
  },
];

describe('Admin, Home Assistant', () => {
  it.each(states)('draws $name', async ({ status, badge, shows }) => {
    renderAdmin(houseModule, 'home-assistant', { api: { 'GET /house/link/status': () => status } });
    expect(await screen.findByText(badge)).toBeInTheDocument();
    for (const words of shows) {
      expect(screen.getAllByText(words).length).toBeGreaterThan(0);
    }
  });

  it('leaves out the address when none came', async () => {
    renderAdmin(houseModule, 'home-assistant', {
      api: { 'GET /house/link/status': () => houseLinkStatus({ address: undefined }) },
    });
    await screen.findByText('Connected');
    expect(screen.queryByText('From')).not.toBeInTheDocument();
  });

  it('shows a made token once, with Copy', async () => {
    const secret = 'hd_link_EXAMPLE_0000_FAKE';
    let isMade = false;
    renderAdmin(houseModule, 'home-assistant', {
      api: {
        'GET /house/link/status': () =>
          houseLinkStatus(isMade ? { ...idle } : { ...idle, hasToken: false, token: undefined }),
        'POST /house/link/token': () => {
          isMade = true;
          return houseLinkTokenMade({ secret });
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Make a token' }));
    expect(await screen.findByText(secret)).toBeInTheDocument();
    expect(screen.getByText('Shown once.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Copy the token' })).toBeInTheDocument();
  });

  it.each([
    { button: 'New token', title: 'Make a new token?', confirm: 'Make a new token', route: 'POST' },
    { button: 'Revoke', title: 'Revoke the token?', confirm: 'Revoke', route: 'DELETE' },
  ])('asks before $button', async ({ button, title, confirm, route }) => {
    const sent: string[] = [];
    renderAdmin(houseModule, 'home-assistant', {
      api: {
        'GET /house/link/status': () => houseLinkStatus(),
        'POST /house/link/token': () => {
          sent.push('POST');
          return houseLinkTokenMade();
        },
        'DELETE /house/link/token': () => {
          sent.push('DELETE');
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: button }));
    expect(screen.getByText(title)).toBeInTheDocument();
    expect(sent).toEqual([]);
    await userEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: confirm }),
    );
    await waitFor(() => {
      expect(sent).toEqual([route]);
    });
  });
});

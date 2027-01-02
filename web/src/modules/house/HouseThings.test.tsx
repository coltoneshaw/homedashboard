import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule, refuse } from '@/test/renderUi';
import {
  house,
  houseDoor,
  houseLight,
  houseSensor,
  houseSignals,
  houseSwitch,
} from '@/test/wireFixtures';
import type { House } from '@/lib/wire';
import { houseModule } from './module';

function draw(answer: () => House, api = {}) {
  return renderModule(houseModule, { at: '/house', api: { 'GET /house': answer, ...api } });
}

describe('the Rooms tile', () => {
  it('counts lights only, and lists rooms before switches', async () => {
    draw(() => house({ switches: [houseSwitch()] }));
    expect(await screen.findByText('1 of 3 lights on')).toBeVisible();
    const list = screen.getByRole('list', { name: 'Rooms' });
    const names = within(list)
      .getAllByRole('switch')
      .map((each) => each.getAttribute('aria-label'));
    expect(names).toEqual(['Kitchen lights', 'Porch lights', 'Coffee plug']);
  });

  it.each([
    {
      what: 'temperature, humidity and motion on the room second line',
      sensors: [
        houseSensor(),
        houseSensor({ id: 's.h', what: 'humidity', value: '45', unit: '%' }),
        houseSensor({ id: 's.m', what: 'motion', value: undefined, unit: undefined, isOn: true }),
      ],
      seen: '1 of 2 on · 70° · 45% · Motion seen',
    },
    {
      what: 'motion clear',
      sensors: [houseSensor({ id: 's.m', what: 'motion', value: undefined, isOn: false })],
      seen: '1 of 2 on · Motion clear',
    },
    {
      what: 'nothing from a sensor that cannot be reached',
      sensors: [houseSensor({ isUnreachable: true })],
      seen: '1 of 2 on',
    },
    {
      what: 'no battery, power, light level or air',
      sensors: [houseSensor({ id: 's.b', what: 'battery', value: '80', unit: '%' })],
      seen: '1 of 2 on',
    },
  ])('shows $what', async ({ sensors, seen }) => {
    draw(() => house({ sensors }));
    const card = await screen.findByRole('switch', { name: 'Kitchen lights' });
    expect(within(card).getByText(seen)).toBeVisible();
  });

  it('presses a switch with PUT /house/switches/{id}', async () => {
    let asked: unknown;
    let isOn = true;
    draw(() => house({ switches: [houseSwitch({ isOn })] }), {
      'PUT /house/switches/{id}': (given: { path: unknown; body: unknown }) => {
        asked = given;
        isOn = false;
        return house({ switches: [houseSwitch({ isOn })] });
      },
    });
    const plug = await screen.findByRole('switch', { name: 'Coffee plug' });
    expect(plug).toBeChecked();
    expect(within(plug).getByText('Kitchen · On')).toBeVisible();
    await userEvent.click(plug);
    await waitFor(() => {
      expect(screen.getByRole('switch', { name: 'Coffee plug' })).not.toBeChecked();
    });
    expect(asked).toMatchObject({
      path: { id: 'switch.coffee_plug' },
      body: { isOn: false },
    });
  });

  it('says the server sentence when a switch did not take', async () => {
    draw(() => house({ switches: [houseSwitch()] }), {
      'PUT /house/switches/{id}': () => refuse(409, 'Home Assistant did not answer.'),
    });
    await userEvent.click(await screen.findByRole('switch', { name: 'Coffee plug' }));
    expect(await screen.findByText('Home Assistant did not answer.')).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Coffee plug' })).toBeChecked();
  });

  it('says Not reachable, shows no old state and takes no press', async () => {
    let sent = false;
    draw(() => house({ switches: [houseSwitch({ isUnreachable: true })] }), {
      'PUT /house/switches/{id}': () => {
        sent = true;
        return house();
      },
    });
    const plug = await screen.findByRole('switch', { name: 'Coffee plug' });
    expect(within(plug).getByText('Kitchen · Not reachable')).toBeVisible();
    expect(plug).not.toBeChecked();
    expect(plug).toBeDisabled();
    await userEvent.click(plug);
    expect(sent).toBe(false);
  });
});

describe('Around the house with sensors', () => {
  it.each([
    { what: 'leak', status: 'Kitchen · Wet' },
    { what: 'smoke', status: 'Kitchen · Smoke' },
  ] as const)('puts a $what first, and counts it', async ({ what, status }) => {
    draw(() =>
      house({
        lights: [houseLight()],
        sensors: [
          houseSensor({ id: 's.a', name: 'Sink alarm', what, value: undefined, isOn: true }),
        ],
      }),
    );
    expect(await screen.findByText('1 need a look')).toBeVisible();
    expect(screen.getByText(status)).toBeVisible();
    const rows = screen.getAllByText(/Sink alarm|Front door/).map((each) => each.textContent);
    expect(rows).toEqual(['Sink alarm', 'Front door']);
  });

  it('says nothing of a dry leak sensor', async () => {
    draw(() => house({ sensors: [houseSensor({ what: 'leak', value: undefined, isOn: false })] }));
    expect(await screen.findByText('All good')).toBeVisible();
  });

  it.each([
    { isOn: true, words: 'Unlocked · Open', isLocked: false },
    { isOn: false, words: 'Locked · Closed', isLocked: true },
  ])('joins a door contact to its lock: $words', async ({ isOn, words, isLocked }) => {
    draw(() =>
      house({
        signals: houseSignals({ doors: [houseDoor({ isLocked })] }),
        sensors: [
          houseSensor({ id: 's.d', name: 'Front door', what: 'door', value: undefined, isOn }),
        ],
      }),
    );
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('leaves a lock alone when its contact cannot be reached', async () => {
    draw(() =>
      house({
        sensors: [
          houseSensor({
            id: 's.d',
            name: 'Front door',
            what: 'door',
            value: undefined,
            isOn: true,
            isUnreachable: true,
          }),
        ],
      }),
    );
    expect(await screen.findByText('Locked')).toBeVisible();
  });
});

describe('the Rooms sheet', () => {
  it('shows the switches and the readings only it carries', async () => {
    draw(() =>
      house({
        switches: [houseSwitch()],
        sensors: [
          houseSensor({ id: 's.b', name: 'Door battery', what: 'battery', value: '80', unit: '%' }),
        ],
      }),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Open Rooms full screen' }));
    const sheet = await screen.findByRole('dialog', { name: /Rooms/ });
    expect(within(sheet).getByRole('heading', { name: 'Switches' })).toBeVisible();
    expect(within(sheet).getByText('Kitchen · Battery 80%')).toBeVisible();
  });
});

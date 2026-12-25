import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Settings, SettingsInput } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { settings } from '@/test/wireFixtures';
import { HouseholdAdmin } from './HouseholdAdmin';

// The sample place (seed.SamplePlace), never a real one.
const sample = { latitude: 40, longitude: -90 };

function server(start: Partial<Settings>) {
  let held = settings(start);
  const sent: SettingsInput[] = [];
  stubApi({
    'GET /settings': () => held,
    'PUT /settings': ({ body }) => {
      sent.push(body);
      held = settings({
        ...held,
        ...body,
        placeSet: typeof body.latitude === 'number',
        latitude: body.latitude ?? null,
        longitude: body.longitude ?? null,
      });
      return held;
    },
  });
  return sent;
}

describe('HouseholdAdmin, the name', () => {
  it('shows the name and saves a new one with the rest', async () => {
    const sent = server({ householdName: 'The Alder House' });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    const name = await screen.findByLabelText('Name');
    expect(name).toHaveValue('The Alder House');
    await userEvent.clear(name);
    await userEvent.type(name, ' Elm House ');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved.')).toBeVisible();
    expect(sent[0]).toMatchObject({ householdName: 'Elm House', timezone: 'America/Chicago' });
  });

  it.each([
    { typed: 'x'.repeat(29), counted: false },
    { typed: 'x'.repeat(30), counted: true },
    { typed: 'x'.repeat(40), counted: true },
  ])('counts the name from 30 characters: $counted', async ({ typed, counted }) => {
    server({ householdName: typed });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    await screen.findByLabelText('Name');
    const count = `${String(typed.length)} / 40`;
    if (counted) expect(screen.getByText(count)).toBeVisible();
    else expect(screen.queryByText(count)).not.toBeInTheDocument();
  });

  it("puts the server's sentence about the name under the name", async () => {
    stubApi({
      'GET /settings': () => settings(),
      'PUT /settings': () =>
        refuse(422, 'validation failed', {
          errors: [
            {
              location: 'body.householdName',
              message: 'The household name needs a letter or a number.',
            },
          ],
        }),
    });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Save' }));
    const said = await screen.findByText('The household name needs a letter or a number.');
    expect(said).toBeVisible();
    expect(screen.getByLabelText('Name')).toHaveAccessibleDescription(
      'The household name needs a letter or a number.',
    );
    expect(screen.queryByText('That did not save')).not.toBeInTheDocument();
  });
});

describe('HouseholdAdmin', () => {
  it('shows the saved place and saves a new one', async () => {
    const sent = server({ ...sample, placeSet: true });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    expect(await screen.findByLabelText('Latitude')).toHaveValue('40');
    expect(screen.getByLabelText('Longitude')).toHaveValue('-90');

    await userEvent.clear(screen.getByLabelText('Latitude'));
    await userEvent.type(screen.getByLabelText('Latitude'), '41.5');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved.')).toBeVisible();
    expect(sent[0]).toMatchObject({ latitude: 41.5, longitude: -90 });
    expect(screen.getByLabelText('Latitude')).toHaveValue('41.5');
  });

  it('keeps the place when another setting is saved', async () => {
    const sent = server({ ...sample, placeSet: true });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    const dinner = await screen.findByLabelText('Dinner time');
    await userEvent.clear(dinner);
    await userEvent.type(dinner, '19:00');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved.')).toBeVisible();
    expect(sent).toHaveLength(1);
    expect(sent[0]).toMatchObject({ dinnerTime: '19:00', ...sample });
    expect(sent[0]?.clearPlace).toBeUndefined();
  });

  it.each([
    ['latitude only', '40', ''],
    ['longitude only', '', '-90'],
  ])('refuses %s before sending anything', async (_name, lat, lon) => {
    const sent = server({});
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    await screen.findByLabelText('Latitude');
    if (lat) await userEvent.type(screen.getByLabelText('Latitude'), lat);
    if (lon) await userEvent.type(screen.getByLabelText('Longitude'), lon);
    expect(screen.getByText(/Fill in both the latitude and the longitude/)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    expect(sent).toHaveLength(0);
  });

  it('clears the place when both fields are emptied', async () => {
    const sent = server({ ...sample, placeSet: true });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    await userEvent.clear(await screen.findByLabelText('Latitude'));
    await userEvent.clear(screen.getByLabelText('Longitude'));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved.')).toBeVisible();
    expect(sent[0]).toMatchObject({ clearPlace: true });
    expect(sent[0]?.latitude).toBeUndefined();
  });

  it("shows the server's 422", async () => {
    stubApi({
      'GET /settings': () => settings(),
      'PUT /settings': () =>
        refuse(422, 'latitude and longitude are both given or both left empty'),
    });
    renderUi(<HouseholdAdmin />, { surface: 'admin' });
    await userEvent.type(await screen.findByLabelText('Latitude'), '40');
    await userEvent.type(screen.getByLabelText('Longitude'), '-90');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(/both given or both left empty/)).toBeVisible();
  });
});

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  idleAlbum,
  idleAlbums,
  idlePreview,
  integration,
  integrationField,
} from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

function immich({
  album = '',
  ...extra
}: { album?: string } & Partial<ReturnType<typeof integration>> = {}) {
  return integration({
    key: 'immich',
    name: 'Immich',
    state: 'connected',
    fields: [
      integrationField({ key: 'url', label: 'Immich address', value: 'https://photos.test' }),
      integrationField({
        key: 'album',
        label: 'Album',
        value: album,
        isRequired: false,
        ...(album !== '' && { valueName: 'Family', valueCount: 120 }),
      }),
    ],
    ...extra,
  });
}

const noop = () => undefined;

describe('the Immich album pick', () => {
  it.each([
    ['not_set_up', 'Not set up yet. Set the address and keys first.'],
    ['wrong_key', 'The key was refused. Type it again in Edit, or connect again.'],
    ['missing_permission', 'The key works but is not allowed to do this. Give it album.read.'],
    ['unreachable', 'It did not answer. Check the address and that the service is running.'],
  ] as const)('says what Immich answered when it is %s, with no list', async (state, words) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [immich()] }),
      'GET /integrations/immich/albums': () =>
        idleAlbums({
          state,
          albums: [],
          missing: state === 'missing_permission' ? 'album.read' : '',
        }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    expect(await row.findByText(words)).toBeVisible();
    expect(row.queryByRole('combobox')).toBeNull();
  });

  it.each(['needs_setup', 'needs_connecting', 'ready'] as const)(
    'is not offered, and asks Immich nothing, while the card is %s',
    async (state) => {
      let asked = 0;
      stubApi({
        'GET /modules': () => ({ modules: [], widgets: [] }),
        'GET /integrations': () => ({ integrations: [immich({ state })] }),
        'GET /integrations/immich/albums': () => {
          asked += 1;
          return idleAlbums();
        },
      });
      renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
      const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
      expect(row.queryByText('Album')).toBeNull();
      expect(asked).toBe(0);
    },
  );

  it('is offered on a card that is failing, to pick another album', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({
        integrations: [
          immich({
            state: 'failing',
            failure: 'The album was not found in Immich. Pick one in Admin.',
          }),
        ],
      }),
      'GET /integrations/immich/albums': () => idleAlbums(),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    expect(await row.findByRole('combobox', { name: /Pick an album/ })).toBeVisible();
  });

  it('shows why the list could not be had', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [immich()] }),
      'GET /integrations/immich/albums': () => refuse(500, 'Could not ask Immich.'),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    expect(await row.findByRole('alert')).toBeVisible();
    expect(row.queryByRole('combobox')).toBeNull();
  });

  it('goes back to the name and Change after another album is saved', async () => {
    let kept = immich({ album: 'a-1' });
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [kept] }),
      'GET /integrations/immich/albums': () =>
        idleAlbums({ albums: [idleAlbum(), idleAlbum({ id: 'a-2', name: 'Trips', count: 40 })] }),
      'GET /integrations/immich/albums/{id}/preview': () => idlePreview(),
      'PUT /integrations/{key}': () => {
        kept = immich({ album: 'a-2' });
        return kept;
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    await userEvent.click(await row.findByRole('button', { name: 'Change' }));
    // The album that is picked now cannot be saved again.
    expect(await row.findByRole('combobox', { name: /Pick an album/ })).toBeVisible();
    expect(row.getByRole('button', { name: 'Save' })).toBeDisabled();
    await userEvent.click(row.getByRole('combobox', { name: /Pick an album/ }));
    await userEvent.click(await screen.findByRole('option', { name: 'Trips (40)', hidden: true }));
    await userEvent.click(row.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(row.queryByRole('combobox')).toBeNull();
    });
    expect(row.getByRole('button', { name: 'Change' })).toBeVisible();
  });

  it('says there are more albums than are listed', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [immich()] }),
      'GET /integrations/immich/albums': () => idleAlbums({ more: true }),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    expect(await row.findByText(/more albums than the first 1/)).toBeVisible();
  });

  it('previews the chosen album, then saves it while saying so, and says it by name', async () => {
    let kept = immich();
    const saved: unknown[] = [];
    let land: () => void = noop;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here has no withResolvers
    const landed = new Promise<void>((resolve) => {
      land = resolve;
    });
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [kept] }),
      'GET /integrations/immich/albums': () =>
        idleAlbums({ albums: [idleAlbum(), idleAlbum({ id: 'a-2', name: 'Trips', count: 40 })] }),
      'GET /integrations/immich/albums/{id}/preview': () => idlePreview(),
      'PUT /integrations/{key}': async ({ body }) => {
        saved.push(body.settings);
        // Held open until the test lets the save land: nothing depends on time.
        await landed;
        kept = immich({ album: 'a-2' });
        return kept;
      },
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    expect(await row.findByRole('combobox', { name: /Pick an album/ })).toBeVisible();
    // Nothing chosen: Save waits, and no photos yet.
    expect(row.getByRole('button', { name: 'Save' })).toBeDisabled();
    expect(row.queryByRole('list', { name: /Photos from/ })).toBeNull();
    await userEvent.click(row.getByRole('combobox', { name: /Pick an album/ }));
    await userEvent.click(await screen.findByRole('option', { name: 'Trips (40)', hidden: true }));
    // The photos show before Save, with the name beside them and no alt text.
    const photos = within(await row.findByRole('list', { name: 'Photos from Trips' }));
    expect(photos.getAllByRole('listitem')).toHaveLength(3);
    expect(row.getByText('Photos from Trips')).toBeVisible();
    // The photos sit between the pick and Save, so the album is seen before it is chosen.
    const save = row.getByRole('button', { name: 'Save' });
    expect(photos.getAllByRole('listitem')[0]?.compareDocumentPosition(save) ?? 0).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
    const images = photos.getAllByRole('presentation', { hidden: true });
    for (const image of images) {
      expect(image).toHaveAttribute('alt', '');
    }
    await userEvent.click(row.getByRole('button', { name: 'Save' }));
    expect(await row.findByText('Saving. Immich is being read.')).toBeVisible();
    expect(row.getByRole('button', { name: 'Save' })).toBeDisabled();
    land();
    await waitFor(() => {
      expect(saved).toEqual([{ url: 'https://photos.test', album: 'a-2' }]);
    });
    expect(await row.findByText('Family · 120 photos')).toBeVisible();
    expect(row.getByRole('button', { name: 'Change' })).toBeVisible();
    expect(row.queryByRole('combobox')).toBeNull();
  });

  it('opens the list again on Change, and Cancel closes it', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [immich({ album: 'a-1' })] }),
      'GET /integrations/immich/albums': () => idleAlbums(),
      'GET /integrations/immich/albums/{id}/preview': () => idlePreview(),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    expect(row.queryByRole('combobox')).toBeNull();
    // The album's id is said nowhere on the card.
    expect(row.queryByText(/a-1/)).toBeNull();
    await userEvent.click(await row.findByRole('button', { name: 'Change' }));
    expect(await row.findByRole('combobox', { name: /Pick an album/ })).toBeVisible();
    await userEvent.click(row.getByRole('button', { name: 'Cancel' }));
    expect(row.queryByRole('combobox')).toBeNull();
  });

  it.each([
    [422, 'That album is not in Immich. Pick one from the list.'],
    [422, 'Immich did not answer. Nothing was saved.'],
    [403, 'This needs a parent.'],
  ])('shows the server sentence when saving is refused with %i: %s', async (status, sentence) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [immich()] }),
      'GET /integrations/immich/albums': () => idleAlbums(),
      'GET /integrations/immich/albums/{id}/preview': () => idlePreview(),
      'PUT /integrations/{key}': () => refuse(status, sentence),
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    await userEvent.click(await row.findByRole('combobox', { name: /Pick an album/ }));
    await userEvent.click(
      await screen.findByRole('option', { name: 'Family (120)', hidden: true }),
    );
    await userEvent.click(row.getByRole('button', { name: 'Save' }));
    expect(await row.findByText(sentence)).toBeVisible();
  });

  it.each([
    ['no photos', idlePreview({ photos: [] }), 'No photos in Family.'],
    [
      'Immich not answering',
      idlePreview({ state: 'unreachable', photos: [] }),
      'It did not answer. Check the address and that the service is running.',
    ],
  ])('says so when the preview has %s', async (_name, preview, words) => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /integrations': () => ({ integrations: [immich()] }),
      'GET /integrations/immich/albums': () => idleAlbums(),
      'GET /integrations/immich/albums/{id}/preview': () => preview,
    });
    renderUi(<AdminPage />, { route: '/integrations', surface: 'admin' });
    const row = within(await screen.findByRole('listitem', { name: 'Immich' }));
    await userEvent.click(await row.findByRole('combobox', { name: /Pick an album/ }));
    await userEvent.click(
      await screen.findByRole('option', { name: 'Family (120)', hidden: true }),
    );
    expect(await row.findByText(words)).toBeVisible();
  });
});

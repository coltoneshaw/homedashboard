import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ThemeCopyInput, ThemeCustomInput, ThemeRun, Themes } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { ThemesAdmin } from './ThemesAdmin';

/**
A server that keeps the themes the way the real one does, less the calendar:
a theme with a run is taken to be in it.
*/
function themesServer() {
  let shown = '';
  let run: ThemeRun | undefined;
  const sent: string[] = [];
  const state = (): Themes => ({
    active: shown === '' ? (run ? 'christmas' : 'everyday') : shown,
    shown,
    themes: [
      { key: 'everyday', isCustom: false },
      { key: 'christmas', isCustom: false, ...(run && { run }) },
    ],
  });
  stubApi({
    'GET /themes': () => state(),
    'PUT /themes/shown': ({ body }) => {
      shown = body.theme;
      sent.push(`show ${shown}`);
      return state();
    },
    'DELETE /themes/shown': () => {
      shown = '';
      sent.push('follow');
      return new Response(null, { status: 204 });
    },
    'PUT /themes/{key}/run': ({ body }) => {
      run = body;
      sent.push('run');
      return state();
    },
    'DELETE /themes/{key}/run': () => {
      run = undefined;
      sent.push('stop');
      return new Response(null, { status: 204 });
    },
  });
  return { sent, run: () => run };
}

function customServer(options: { refusing?: { status: number; sentence: string } } = {}) {
  const customs: Themes['themes'] = [];
  const sent: { copy?: ThemeCopyInput; save?: ThemeCustomInput; removed?: string | undefined } = {};
  const state = (): Themes => ({
    active: 'everyday',
    shown: '',
    themes: [
      { key: 'everyday', isCustom: false },
      { key: 'christmas', isCustom: false },
      ...customs,
    ],
  });
  stubApi({
    'GET /themes': () => state(),
    'POST /themes': ({ body }) => {
      if (options.refusing) return refuse(options.refusing.status, options.refusing.sentence);
      sent.copy = body;
      customs.push({
        key: 'custom-1',
        isCustom: true,
        name: body.name,
        copiedFrom: body.copiedFrom,
        look: body.look,
      });
      return state();
    },
    'PUT /themes/{key}': ({ body }) => {
      if (options.refusing) return refuse(options.refusing.status, options.refusing.sentence);
      sent.save = body;
      customs[0] = {
        ...customs[0],
        key: 'custom-1',
        isCustom: true,
        name: body.name,
        look: body.look,
      };
      return state();
    },
    'DELETE /themes/{key}': ({ path }) => {
      if (options.refusing) return refuse(options.refusing.status, options.refusing.sentence);
      sent.removed = path['key'];
      customs.length = 0;
      return new Response(null, { status: 204 });
    },
  });
  return sent;
}

const row = (name: string) => within(screen.getByRole('row', { name: new RegExp(`^${name}`) }));

describe('ThemesAdmin', () => {
  it('says which theme is on and why, and shows another when asked', async () => {
    const server = themesServer();
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    expect(await screen.findByText('The wall is showing Everyday')).toBeVisible();
    expect(screen.getByText('No other theme is running today.')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Christmas colors' })).toBeVisible();
    expect(row('Everyday').getByText('Showing now')).toBeVisible();
    expect(row('Everyday').getByText('Whenever nothing else is showing')).toBeVisible();
    expect(row('Christmas').getByText('Only when picked')).toBeVisible();
    // Everyday is what is left when nothing else runs, so it has no dates.
    expect(row('Everyday').queryByRole('button', { name: /Change when/ })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Show Christmas now' }));
    expect(await screen.findByText('The wall is showing Christmas')).toBeVisible();
    expect(screen.getByText(/A parent picked it/)).toBeVisible();
    expect(row('Christmas').getByText('Showing now')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Follow the dates' }));
    expect(await screen.findByText('The wall is showing Everyday')).toBeVisible();
    expect(server.sent).toEqual(['show christmas', 'follow']);
  });

  it('sets when a theme runs by itself, and stops it', async () => {
    const server = themesServer();
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Change when Christmas runs' }),
    );
    const editor = within(await screen.findByRole('dialog', { name: 'When Christmas runs' }));
    await userEvent.selectOptions(editor.getByLabelText('To, month'), 'January');
    await userEvent.clear(editor.getByLabelText('To, day'));
    await userEvent.type(editor.getByLabelText('To, day'), '1');
    await userEvent.click(editor.getByRole('button', { name: 'Save' }));

    expect(await row('Christmas').findByText('December 1 to January 1')).toBeVisible();
    expect(server.run()).toEqual({ from: { month: 12, day: 1 }, to: { month: 1, day: 1 } });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.getByText(/It is its time of year/)).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Change when Christmas runs' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Only when picked' }));
    expect(await row('Christmas').findByText('Only when picked')).toBeVisible();
    expect(server.sent).toEqual(['run', 'stop']);
  });

  it('says why when the server refuses', async () => {
    stubApi({
      'GET /themes': () => ({
        active: 'everyday',
        shown: '',
        themes: [
          { key: 'everyday', isCustom: false },
          { key: 'christmas', isCustom: false },
        ],
      }),
      'PUT /themes/shown': () => refuse(403, 'This needs a parent.'),
    });
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Show Christmas now' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('This needs a parent.');
  });

  describe('custom themes', () => {
    it('copies a preset with its colors, lists the copy, and draws a preview of both schemes', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      await userEvent.click(await screen.findByRole('button', { name: 'Copy Christmas' }));
      const dialog = within(await screen.findByRole('dialog', { name: 'Copy Christmas' }));
      expect(dialog.getByLabelText('Name')).toHaveValue('Christmas copy');
      expect(dialog.getByRole('group', { name: 'Preview' })).toBeVisible();
      const dark = within(dialog.getByRole('radiogroup', { name: 'Dark color' }));
      await userEvent.click(dark.getByRole('radio', { name: 'Navy' }));
      expect(dark.getByRole('radio', { name: 'Navy' })).toBeChecked();
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      expect(
        await row('Christmas copy').findByRole('button', { name: 'Edit Christmas copy' }),
      ).toBeVisible();
      expect(sent.copy?.copiedFrom).toBe('christmas');
      expect(sent.copy?.name).toBe('Christmas copy');
      expect(sent.copy?.look.primary).toHaveLength(10);
      expect(sent.copy?.look.banner?.greeting).toBe('Merry Christmas');
    });

    it.each([
      [422, 'The active color is too faint on the page.'],
      [409, 'There are already twelve themes.'],
    ])(
      'shows the server sentence beside the editor when a copy is refused with %i',
      async (status, sentence) => {
        customServer({ refusing: { status, sentence } });
        renderUi(<ThemesAdmin />, { surface: 'admin' });
        await userEvent.click(await screen.findByRole('button', { name: 'Copy Christmas' }));
        const dialog = within(await screen.findByRole('dialog', { name: 'Copy Christmas' }));
        await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
        expect(await dialog.findByText(sentence)).toBeVisible();
        expect(screen.getByRole('dialog', { name: 'Copy Christmas' })).toBeVisible();
      },
    );

    it('changes a custom theme, and removes it after asking', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      await userEvent.click(await screen.findByRole('button', { name: 'Copy Christmas' }));
      await userEvent.click(
        within(await screen.findByRole('dialog')).getByRole('button', { name: 'Save' }),
      );
      await userEvent.click(await screen.findByRole('button', { name: 'Edit Christmas copy' }));
      const dialog = within(await screen.findByRole('dialog', { name: 'Edit Christmas copy' }));
      const name = dialog.getByLabelText('Name');
      await userEvent.clear(name);
      await userEvent.type(name, 'Ours');
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      expect(await screen.findByRole('row', { name: /^Ours/ })).toBeVisible();
      expect(sent.save?.name).toBe('Ours');

      await userEvent.click(screen.getByRole('button', { name: 'Remove Ours' }));
      await userEvent.click(
        within(await screen.findByRole('dialog', { name: 'Remove Ours?' })).getByRole('button', {
          name: 'Remove',
        }),
      );
      await waitFor(() => {
        expect(screen.queryByRole('row', { name: /^Ours/ })).toBeNull();
      });
      expect(sent.removed).toBe('custom-1');
    });
  });
});

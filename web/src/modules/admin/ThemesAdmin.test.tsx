import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ThemeRun, Themes } from '@/lib/wire';
import { json, renderUi, stubApi } from '@/test/renderUi';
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
    themes: [{ key: 'everyday' }, { key: 'christmas', ...(run && { run }) }],
  });
  stubApi({
    'GET /api/v1/themes': () => json(state()),
    'PUT /api/v1/themes/shown': (body) => {
      shown = (body as { theme: string }).theme;
      sent.push(`show ${shown}`);
      return json(state());
    },
    'DELETE /api/v1/themes/shown': () => {
      shown = '';
      sent.push('follow');
      return new Response(null, { status: 204 });
    },
    'PUT /api/v1/themes/christmas/run': (body) => {
      run = body as ThemeRun;
      sent.push('run');
      return json(state());
    },
    'DELETE /api/v1/themes/christmas/run': () => {
      run = undefined;
      sent.push('stop');
      return new Response(null, { status: 204 });
    },
  });
  return { sent, run: () => run };
}

const row = (name: string) => within(screen.getByRole('row', { name: new RegExp(`^${name}`) }));

describe('ThemesAdmin', () => {
  it('says which theme is on and why, and shows another when asked', async () => {
    const server = themesServer();
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    expect(await screen.findByText('The wall is showing Everyday')).toBeVisible();
    expect(screen.getByText('No other theme is running today.')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Christmas colours' })).toBeVisible();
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
      'GET /api/v1/themes': () =>
        json({
          active: 'everyday',
          shown: '',
          themes: [{ key: 'everyday' }, { key: 'christmas' }],
        }),
      'PUT /api/v1/themes/shown': () =>
        json({ title: 'Forbidden', detail: 'This needs a parent.' }, 403),
    });
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Show Christmas now' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('This needs a parent.');
  });
});

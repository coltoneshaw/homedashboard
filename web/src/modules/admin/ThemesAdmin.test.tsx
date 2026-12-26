import { screen, waitFor, within } from '@testing-library/react';
import type { BoundFunctions, queries } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ThemeCopyInput, ThemeCustomInput, ThemeLook, ThemeRun, Themes } from '@/lib/wire';
import { presets, shadesOf } from '@/shared/ds';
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

type Dialog = BoundFunctions<typeof queries>;

const openCopy = async () => {
  await userEvent.click(await screen.findByRole('button', { name: 'Copy Christmas' }));
  return editorPage('Copy Christmas');
};

/**
The editor is a page: the list behind it is hidden, so the whole screen is its scope.
*/
const editorPage = async (title: string) => {
  await screen.findByRole('heading', { name: title });
  return within(document.body);
};

const pick = (dialog: Dialog, group: string, color: string) =>
  userEvent.click(
    within(dialog.getByRole('radiogroup', { name: group })).getByRole('radio', { name: color }),
  );

/**
A server that keeps custom themes: what was sent is kept for the test to read.
*/
function customServer(
  options: {
    refusing?: { status: number; sentence: string };
    refuseRemove?: string;
    shownNow?: boolean;
  } = {},
) {
  const customs: Themes['themes'] = [];
  let refuseRemove = options.refuseRemove;
  const sent: {
    copy?: ThemeCopyInput;
    save?: ThemeCustomInput;
    removed?: string | undefined;
    copies: number;
    allowRemove: () => void;
  } = {
    copies: 0,
    allowRemove: () => {
      refuseRemove = undefined;
    },
  };
  const state = (): Themes => ({
    active: 'everyday',
    shown: options.shownNow ? 'custom-1' : '',
    themes: [
      { key: 'everyday', isCustom: false },
      { key: 'christmas', isCustom: false },
      ...customs,
    ],
  });
  stubApi({
    'GET /themes': () => state(),
    'POST /themes': ({ body }) => {
      sent.copies += 1;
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
      sent.save = body;
      customs[0] = { key: 'custom-1', isCustom: true, name: body.name, look: body.look };
      return state();
    },
    'DELETE /themes/{key}': ({ path }) => {
      if (refuseRemove) return refuse(409, refuseRemove);
      sent.removed = path['key'];
      customs.length = 0;
      return new Response(null, { status: 204 });
    },
  });
  return sent;
}

const row = (name: string) => within(screen.getByRole('row', { name: new RegExp(`^${name}`) }));

const buttonsOf = (theme: string) =>
  row(theme)
    .getAllByRole('button')
    .map((button) => button.textContent);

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

  it('keeps the buttons of a row in one order: Copy, then Dates, then Try on this screen, then Show now', async () => {
    themesServer();
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    await screen.findByText('The wall is showing Everyday');
    expect(buttonsOf('Christmas')).toEqual(['Copy', 'Dates', 'Try on this screen', 'Show now']);
    expect(buttonsOf('Everyday')).toEqual(['Copy', 'Try on this screen']);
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
    expect(server.run()).toEqual({
      kind: 'dates',
      from: { month: 12, day: 1 },
      to: { month: 1, day: 1 },
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.getByText(/It is its time of year/)).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Change when Christmas runs' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Only when picked' }));
    expect(await row('Christmas').findByText('Only when picked')).toBeVisible();
    expect(server.sent).toEqual(['run', 'stop']);
  });

  it('moves the Easter theme with Easter', async () => {
    let run: ThemeRun | undefined;
    const state = (): Themes => ({
      active: 'everyday',
      shown: '',
      themes: [
        { key: 'everyday', isCustom: false },
        { key: 'easter', isCustom: false, ...(run && { run }) },
      ],
    });
    stubApi({
      'GET /themes': () => state(),
      'PUT /themes/{key}/run': ({ body }) => {
        run = body;
        return state();
      },
    });
    renderUi(<ThemesAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Change when Easter runs' }));
    const editor = within(await screen.findByRole('dialog', { name: 'When Easter runs' }));
    await userEvent.selectOptions(editor.getByLabelText('From'), '2 days before Easter');
    await userEvent.click(editor.getByRole('button', { name: 'Save' }));

    expect(
      await row('Easter').findByText('2 days before Easter to 1 day after Easter'),
    ).toBeVisible();
    expect(run).toEqual({ kind: 'easter', fromDays: -2, toDays: 1 });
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
    const christmas = presets[1];
    if (!christmas) throw new Error('no second preset');
    const christmasLook: ThemeLook = {
      ground: christmas.ground,
      primary: [...christmas.primary],
      accent: [...christmas.accent],
      active: [...christmas.active],
      ...(christmas.banner && {
        banner: { fill: [...christmas.banner.fill], greeting: christmas.banner.greeting },
      }),
      decoration: christmas.decoration,
    };

    it('draws the look being made in one framed page, and nothing is saved while it changes', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const page = await openCopy();
      const source = () => page.getByTitle(/ preview$/).getAttribute('src') ?? '';
      expect(source()).toMatch(/^\/preview\/today\?scheme=light&trial=/);
      const tried = decodeURIComponent(source().split('trial=', 2)[1] ?? '');
      expect(JSON.parse(tried)).toMatchObject({ name: 'Christmas copy' });
      await userEvent.click(page.getByRole('radio', { name: 'Dark' }));
      await userEvent.click(page.getByRole('radio', { name: 'Calendar' }));
      expect(source()).toMatch(/^\/preview\/calendar\?scheme=dark&trial=/);
      expect(sent.copy).toBeUndefined();
    });

    it('copies a preset exactly as it is, and lists the copy with the presets', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const dialog = await openCopy();
      expect(dialog.getByLabelText(/Name/)).toHaveValue('Christmas copy');
      expect(dialog.getByTitle('Today preview')).toBeVisible();
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      expect(
        await row('Christmas copy').findByRole('button', { name: 'Edit Christmas copy' }),
      ).toBeVisible();
      expect(sent.copy).toEqual({
        copiedFrom: 'christmas',
        name: 'Christmas copy',
        look: christmasLook,
      });
    });

    it('starts a copy from another ready theme, shown with its colors and dates', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const dialog = await openCopy();
      const group = dialog.getByRole('radiogroup', { name: 'Start from a ready theme' });
      expect(
        within(group).getByRole('radio', { name: /^Christmas, Only when picked/ }),
      ).toBeChecked();
      const everyday = within(group).getByRole('radio', { name: /^Everyday/ });
      await userEvent.click(everyday);
      expect(everyday).toBeChecked();
      expect(dialog.getByLabelText(/Name/)).toHaveValue('Christmas copy');
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      await waitFor(() => {
        expect(sent.copy?.copiedFrom).toBe('everyday');
      });
      expect(sent.copy?.look.ground).toBe(presets[0]?.ground);
    });

    it('warns when a typed color cannot be read, and not before', async () => {
      customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const dialog = await openCopy();
      expect(dialog.queryByText('Hard to read')).toBeNull();
      await userEvent.type(dialog.getByLabelText('Picked and on, any color'), '#ffff00');
      expect(await dialog.findByText('Hard to read')).toBeTruthy();
      expect(dialog.getByText('The active color is too faint on the page.')).toBeTruthy();
    });

    it('makes ten shades from a color picked, and leaves the others as they were', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const dialog = await openCopy();
      const dark = within(dialog.getByRole('radiogroup', { name: 'Buttons and dark tiles' }));
      await userEvent.click(dark.getByRole('radio', { name: 'Navy' }));
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      await screen.findByRole('button', { name: 'Edit Christmas copy' });
      expect(sent.copy?.look).toEqual({ ...christmasLook, primary: [...shadesOf('#2b3a67')] });
      expect(sent.copy?.look.primary[5]).toBe('#2b3a67');
    });

    it('sends one copy however many times Save is tapped in a breath', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const dialog = await openCopy();
      await userEvent.dblClick(dialog.getByRole('button', { name: 'Save' }));
      await screen.findByRole('button', { name: 'Edit Christmas copy' });
      expect(sent.copies).toBe(1);
    });

    it.each([
      [403, 'This needs a parent.'],
      [409, 'There is already a theme with that name.'],
      [422, 'The active color is too faint on the page.'],
    ])(
      'shows the server sentence beside Save when a copy is refused with %i',
      async (status, sentence) => {
        customServer({ refusing: { status, sentence } });
        renderUi(<ThemesAdmin />, { surface: 'admin' });
        const dialog = await openCopy();
        await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
        expect(await dialog.findByText(sentence)).toBeVisible();
        expect(screen.getByRole('heading', { name: 'Copy Christmas' })).toBeVisible();
        expect(dialog.getByLabelText(/Name/)).toHaveValue('Christmas copy');
      },
    );

    it.each([
      {
        name: 'the greeting',
        change: async (d: Dialog) => {
          const field = d.getByLabelText(/Greeting/);
          await userEvent.clear(field);
          await userEvent.type(field, 'Happy Yule');
        },
        check: (look: ThemeLook) => {
          expect(look.banner?.greeting).toBe('Happy Yule');
        },
      },
      {
        name: 'the banner off',
        change: async (d: Dialog) => {
          await userEvent.click(d.getByRole('switch', { name: 'Banner' }));
        },
        check: (look: ThemeLook) => {
          expect(look.banner).toBeUndefined();
        },
      },
      {
        name: 'the banner color',
        change: (d: Dialog) => pick(d, 'Banner color', 'Navy'),
        check: (look: ThemeLook) => {
          expect(look.banner?.fill).toEqual([...shadesOf('#2b3a67')]);
        },
      },
      {
        name: 'the page color',
        change: (d: Dialog) => pick(d, 'Page color', 'Cream'),
        check: (look: ThemeLook) => {
          expect(look.ground).toBe('#fff9e8');
        },
      },
      {
        name: 'the highlight color',
        change: (d: Dialog) => pick(d, 'Highlight color', 'Peach'),
        check: (look: ThemeLook) => {
          expect(look.accent).toEqual([...shadesOf('#ffc6a0')]);
        },
      },
      {
        name: 'the picked color',
        change: (d: Dialog) => pick(d, 'Picked and on', 'Indigo'),
        check: (look: ThemeLook) => {
          expect(look.active).toEqual([...shadesOf('#3f4aa8')]);
        },
      },
      {
        name: 'the decoration',
        change: async (d: Dialog) => {
          await userEvent.click(d.getByRole('radio', { name: 'None' }));
        },
        check: (look: ThemeLook) => {
          expect(look.decoration).toBe('none');
        },
      },
    ])('changes a custom theme: $name is what is sent', async ({ change, check }) => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const first = await openCopy();
      await userEvent.click(first.getByRole('button', { name: 'Save' }));
      await userEvent.click(await screen.findByRole('button', { name: 'Edit Christmas copy' }));
      const dialog = await editorPage('Edit Christmas copy');
      await change(dialog);
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      await waitFor(() => {
        expect(sent.save).toBeDefined();
      });
      expect(sent.save?.name).toBe('Christmas copy');
      check(sent.save?.look ?? christmasLook);
    });

    it('turns a banner on with a greeting for a preset that has none', async () => {
      const sent = customServer();
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      await userEvent.click(await screen.findByRole('button', { name: 'Copy Everyday' }));
      const dialog = await editorPage('Copy Everyday');
      await userEvent.click(dialog.getByRole('switch', { name: 'Banner' }));
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      await screen.findByRole('button', { name: 'Edit Everyday copy' });
      expect(sent.copy?.look.banner?.greeting).toBe('Happy day');
    });

    it('removes a custom theme after asking, and says why when the server refuses', async () => {
      const sent = customServer({ refuseRemove: 'It is showing now. Show another first.' });
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const first = await openCopy();
      await userEvent.click(first.getByRole('button', { name: 'Save' }));
      await userEvent.click(await screen.findByRole('button', { name: 'Remove Christmas copy' }));
      const question = within(
        await screen.findByRole('dialog', { name: 'Remove Christmas copy?' }),
      );
      await userEvent.click(question.getByRole('button', { name: 'Remove' }));
      expect(await question.findByText('It is showing now. Show another first.')).toBeVisible();
      sent.allowRemove();
      await userEvent.click(question.getByRole('button', { name: 'Remove' }));
      await waitFor(() => {
        expect(screen.queryByRole('row', { name: /^Christmas copy/ })).toBeNull();
      });
      expect(sent.removed).toBe('custom-1');
    });

    it('offers no Remove on the theme that is showing now', async () => {
      customServer({ shownNow: true });
      renderUi(<ThemesAdmin />, { surface: 'admin' });
      const first = await openCopy();
      await userEvent.click(first.getByRole('button', { name: 'Save' }));
      expect(await screen.findByRole('button', { name: 'Edit Christmas copy' })).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Remove Christmas copy' })).toBeNull();
    });
  });
});

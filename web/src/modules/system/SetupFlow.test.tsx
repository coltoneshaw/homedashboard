import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { SetupFlow } from './SetupFlow';

const CODE = 'K7QM-3XPD-HR4T';

async function typeCode() {
  await userEvent.type(screen.getByRole('textbox', { name: /Setup code/ }), CODE);
  await userEvent.click(screen.getByRole('button', { name: 'Next' }));
}

function open(onBack = () => undefined) {
  return renderUi(
    <Routes>
      <Route path="/" element={<SetupFlow onBack={onBack} />} />
      <Route path="/admin/devices" element={<p>Devices page</p>} />
      <Route path="/today" element={<p>Today page</p>} />
    </Routes>,
    { surface: 'admin' },
  );
}

async function fillExisting() {
  await userEvent.type(await screen.findByLabelText(/Parent PIN/), '1111');
  await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
  await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
}

const tooMany = () =>
  Response.json({ detail: 'Slow down.' }, { status: 429, headers: { 'Retry-After': '720' } });

afterEach(() => {
  vi.restoreAllMocks();
});

describe('first time setup', () => {
  it.each([
    {
      case: 'a household with nobody yet',
      firstParent: 'new' as const,
      fields: ['Your name', 'Your PIN', 'Screen name'],
    },
    {
      case: 'a household with a parent',
      firstParent: 'existing' as const,
      fields: ['Parent PIN', 'Screen name'],
    },
  ])('asks for the right form for $case', async ({ firstParent, fields }) => {
    stubApi({ 'POST /session/setup/check': () => ({ firstParent }) });
    open();
    await typeCode();
    for (const label of fields)
      expect(await screen.findByLabelText(new RegExp(label))).toBeVisible();
    if (firstParent === 'existing')
      expect(screen.queryByLabelText(/Your name/)).not.toBeInTheDocument();
  });

  it.each([
    {
      case: 'a wrong code',
      answer: () => refuse(404, 'That code does not work.'),
      says: 'Wrong code.',
    },
    {
      case: 'too many tries',
      answer: () => tooMany(),
      says: 'Too many tries. Try again in 12 min.',
    },
  ])('says $case in plain words', async ({ answer, says }) => {
    stubApi({ 'POST /session/setup/check': answer });
    open();
    await typeCode();
    expect(await screen.findByText(says)).toBeVisible();
  });

  it('sets up the first parent and shows the screen is set up', async () => {
    let sent: unknown;
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'new' }),
      'POST /session/setup': ({ body }) => {
        sent = body;
        return session({ kind: 'pin', canAdmin: true });
      },
    });
    open();
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Your name/), 'Alex');
    await userEvent.type(screen.getByLabelText(/Your PIN/), '4821');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Kitchen wall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Kitchen wall is set up')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Add a device' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Open the wall' })).toBeVisible();
    expect(sent).toMatchObject({
      setupCode: CODE,
      name: 'Alex',
      pin: '4821',
      deviceName: 'Kitchen wall',
      kind: 'wall',
      color: '#9ec9ff',
    });
  });

  it("starts the time zone on the browser's own, and sends what is picked", async () => {
    vi.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions').mockReturnValue({
      timeZone: 'America/Chicago',
    } as Intl.ResolvedDateTimeFormatOptions);
    let sent: unknown;
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'new' }),
      'POST /session/setup': ({ body }) => {
        sent = body;
        return session({ kind: 'pin', canAdmin: true });
      },
    });
    open();
    await typeCode();
    expect(await screen.findByRole('combobox', { name: /Time zone/ })).toHaveValue(
      'America/Chicago',
    );
    await userEvent.type(screen.getByLabelText(/Your name/), 'Alex');
    await userEvent.type(screen.getByLabelText(/Your PIN/), '4821');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Hall is set up')).toBeVisible();
    expect(sent).toMatchObject({ timezone: 'America/Chicago', color: '#9ec9ff' });
  });

  it('offers the person colors as 44px swatches by name, no code, and sends the one tapped', async () => {
    let sent: unknown;
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'new' }),
      'POST /session/setup': ({ body }) => {
        sent = body;
        return session({ kind: 'pin', canAdmin: true });
      },
    });
    open();
    await typeCode();
    const sky = await screen.findByRole('radio', { name: 'Sky' });
    expect(sky).toBeChecked();
    expect(sky).toHaveStyle({ width: '44px', height: '44px' });
    expect(screen.getAllByRole('radio')).toHaveLength(8);
    expect(screen.getByRole('button', { name: 'Set up' }).closest('form')).not.toHaveTextContent(
      '#',
    );
    await userEvent.click(screen.getByRole('radio', { name: 'Pink' }));
    expect(screen.getByRole('radio', { name: 'Pink' })).toBeChecked();
    expect(sky).not.toBeChecked();
    await userEvent.type(screen.getByLabelText(/Your name/), 'Alex');
    await userEvent.type(screen.getByLabelText(/Your PIN/), '4821');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Hall is set up')).toBeVisible();
    expect(sent).toMatchObject({ color: '#ffb3d4' });
  });

  it.each([
    {
      case: 'a taken color',
      status: 409,
      sentence: 'Someone else is already that color.',
      field: 'Your color',
    },
    {
      case: 'a zone the server does not know',
      status: 422,
      sentence: 'That is not a time zone we know.',
      field: 'Time zone',
    },
    {
      case: 'a screen already set up',
      status: 409,
      sentence: 'This screen is already set up.',
      field: undefined,
    },
  ])(
    'shows the sentence for $case, keeps the form and the name',
    async ({ status, sentence, field }) => {
      stubApi({
        'POST /session/setup/check': () => ({ firstParent: 'new' }),
        'POST /session/setup': () => refuse(status, sentence),
      });
      open();
      await typeCode();
      await userEvent.type(await screen.findByLabelText(/Your name/), 'Alex');
      await userEvent.type(screen.getByLabelText(/Your PIN/), '4821');
      await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
      await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
      const said = await screen.findByText(sentence);
      expect(said).toBeVisible();
      // On its own field when it is about one; on the form when it is not.
      if (field) {
        const wrapper = screen.getByText(field, { selector: 'label' }).closest('div');
        expect(wrapper).toContainElement(said);
        expect(screen.queryByText('That did not work')).not.toBeInTheDocument();
      } else {
        expect(screen.getByText('That did not work')).toBeVisible();
      }
      expect(screen.getByRole('button', { name: 'Set up' })).toBeVisible();
      expect(screen.getByLabelText(/Your name/)).toHaveValue('Alex');
      expect(screen.getByLabelText(/Screen name/)).toHaveValue('Hall');
    },
  );

  it('moves the color with the arrow keys, one tab stop, wrapping at the ends', async () => {
    stubApi({ 'POST /session/setup/check': () => ({ firstParent: 'new' }) });
    open();
    await typeCode();
    const sky = await screen.findByRole('radio', { name: 'Sky' });
    const radios = screen.getAllByRole('radio');
    expect(radios.filter((radio) => radio.getAttribute('tabindex') === '0')).toEqual([sky]);
    sky.focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('radio', { name: 'Pink' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Pink' })).toHaveFocus();
    expect(radios.filter((radio) => radio.getAttribute('tabindex') === '0')).toEqual([
      screen.getByRole('radio', { name: 'Pink' }),
    ]);
    await userEvent.keyboard('{ArrowLeft}{ArrowLeft}');
    expect(screen.getByRole('radio', { name: 'Slate' })).toBeChecked();
    await userEvent.keyboard('{ArrowDown}');
    expect(screen.getByRole('radio', { name: 'Sky' })).toBeChecked();
  });

  it('sends no time zone when the browser has none we know, and says none is picked', async () => {
    vi.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions').mockReturnValue({
      timeZone: 'Not/AZone',
    } as Intl.ResolvedDateTimeFormatOptions);
    let sent: Record<string, unknown> = {};
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'new' }),
      'POST /session/setup': ({ body }) => {
        sent = { ...body };
        return session({ kind: 'pin', canAdmin: true });
      },
    });
    open();
    await typeCode();
    const zone = await screen.findByRole('combobox', { name: /Time zone/ });
    expect(zone instanceof HTMLInputElement && zone.value).toBe('');
    await userEvent.type(screen.getByLabelText(/Your name/), 'Alex');
    await userEvent.type(screen.getByLabelText(/Your PIN/), '4821');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Hall is set up')).toBeVisible();
    expect(sent).not.toHaveProperty('timezone');
  });

  it('sends no name for an existing parent, and says Wrong PIN', async () => {
    const sent: unknown[] = [];
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': ({ body }) => {
        sent.push(body);
        return refuse(401, 'Wrong PIN.');
      },
    });
    open();
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Parent PIN/), '1111');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Wrong PIN.')).toBeVisible();
    expect(sent).toEqual([{ setupCode: CODE, pin: '1111', deviceName: 'Hall', kind: 'wall' }]);
  });

  it('offers a new code, and no retry, after five wrong PINs', async () => {
    let tries = 0;
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => {
        tries += 1;
        return refuse(401, 'Wrong PIN.');
      },
    });
    open();
    await typeCode();
    for (let index = 0; index < 5; index += 1) {
      await fillExisting();
      if (index === 4) continue;
      expect(await screen.findByText('Wrong PIN.')).toBeVisible();
      await userEvent.clear(screen.getByLabelText(/Screen name/));
    }
    expect(await screen.findByText(/A new one prints in the server log on the hour/)).toBeVisible();
    expect(tries).toBe(5);
    expect(screen.getByRole('button', { name: 'Get a new code' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Set up' })).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/Parent PIN/)).not.toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: /Setup code/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Get a new code' }));
    expect(screen.getByRole('textbox', { name: /Setup code/ })).toHaveValue('');
  });

  it('treats a 429 on the finish step as a dead code', async () => {
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => tooMany(),
    });
    open();
    await typeCode();
    await fillExisting();
    expect(await screen.findByText(/A new one prints in the server log on the hour/)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Set up' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Get a new code' })).toBeVisible();
  });

  it('treats a 404 on the finish step as a dead code', async () => {
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => refuse(404, 'That code does not work.'),
    });
    open();
    await typeCode();
    await fillExisting();
    expect(await screen.findByText(/A new one prints in the server log on the hour/)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Set up' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Get a new code' })).toBeVisible();
  });

  it('clears the PIN after a wrong one and the code after going back', async () => {
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => refuse(401, 'Wrong PIN.'),
    });
    open();
    await typeCode();
    await fillExisting();
    expect(await screen.findByText('Wrong PIN.')).toBeVisible();
    expect(screen.getByLabelText(/Parent PIN/)).toHaveValue('');
    await userEvent.click(screen.getByRole('link', { name: 'Back' }));
    expect(screen.getByRole('textbox', { name: /Setup code/ })).toHaveValue('');
  });

  it.each([
    { status: 409, sentence: 'This screen is already set up.' },
    { status: 422, sentence: 'Pick a PIN with 4 to 8 digits.' },
  ])('shows the server sentence for a $status', async ({ status, sentence }) => {
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => refuse(status, sentence),
    });
    open();
    await typeCode();
    await fillExisting();
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Set up' })).toBeVisible();
  });

  it.each([
    { case: 'a phone', width: 390, height: 844, kind: 'Browser' },
    { case: 'a phone held sideways', width: 844, height: 390, kind: 'Browser' },
    { case: 'a tablet', width: 768, height: 1024, kind: 'Wall' },
    { case: 'a wall', width: 2560, height: 1440, kind: 'Wall' },
    { case: 'a screen that gives no size', width: 0, height: 0, kind: 'Wall' },
  ])('starts Kind as $kind on $case', async ({ width, height, kind }) => {
    vi.spyOn(globalThis.screen, 'width', 'get').mockReturnValue(width);
    vi.spyOn(globalThis.screen, 'height', 'get').mockReturnValue(height);
    stubApi({ 'POST /session/setup/check': () => ({ firstParent: 'existing' }) });
    open();
    await typeCode();
    expect(await screen.findByRole('combobox', { name: /Kind/ })).toHaveDisplayValue(kind);
  });

  it('asks for the code again after a reload on the details step, storing neither code nor PIN', async () => {
    sessionStorage.clear();
    stubApi({ 'POST /session/setup/check': () => ({ firstParent: 'existing' }) });
    const first = renderUi(<SetupFlow onBack={() => undefined} />, { surface: 'admin' });
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Parent PIN/), '1111');
    expect(JSON.stringify(Object.entries(sessionStorage))).not.toMatch(/K7QM|1111/);
    first.unmount();
    sessionStorage.setItem('claim.setupStep', 'details');
    renderUi(<SetupFlow onBack={() => undefined} />, { surface: 'admin' });
    expect(await screen.findByText('Type the setup code again.')).toBeVisible();
  });

  it.each([
    { case: 'a short PIN', pin: '11' },
    { case: 'letters', pin: 'abcd' },
    { case: 'nine digits', pin: '123456789' },
  ])('says what is wrong with $case', async ({ pin }) => {
    stubApi({ 'POST /session/setup/check': () => ({ firstParent: 'existing' }) });
    open();
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Parent PIN/), pin);
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Not 4 to 8 digits.')).toBeVisible();
  });

  it('forgets the setup screen once setup is done', async () => {
    sessionStorage.setItem('claim.firstTime', '1');
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => session({ kind: 'pin', canAdmin: true }),
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
    });
    open();
    await typeCode();
    await fillExisting();
    await userEvent.click(await screen.findByRole('button', { name: 'Open the wall' }));
    expect(await screen.findByText('Today page')).toBeVisible();
    expect(sessionStorage.getItem('claim.firstTime')).toBeNull();
  });

  it('still works when storage throws', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('off');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('off');
    });
    stubApi({ 'POST /session/setup/check': () => ({ firstParent: 'existing' }) });
    open();
    await typeCode();
    expect(await screen.findByLabelText(/Parent PIN/)).toBeVisible();
  });

  it('sends kind browser when Browser is picked', async () => {
    let sent: unknown;
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': ({ body }) => {
        sent = body;
        return session({ kind: 'pin', canAdmin: true });
      },
    });
    open();
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Parent PIN/), '1111');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: /Kind/ }), 'Browser');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Hall is set up')).toBeVisible();
    expect(sent).toMatchObject({ kind: 'browser' });
  });

  it('does not send twice while the first try is pending', async () => {
    let sends = 0;
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => {
        sends += 1;
        return session({ kind: 'pin', canAdmin: true });
      },
    });
    open();
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Parent PIN/), '1111');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    const button = screen.getByRole('button', { name: 'Set up' });
    await userEvent.click(button);
    await userEvent.click(button);
    expect(await screen.findByText('Hall is set up')).toBeVisible();
    expect(sends).toBe(1);
  });

  it.each([
    { button: 'Add a device', page: 'Devices page' },
    { button: 'Open the wall', page: 'Today page' },
  ])('$button goes to its page once the session is kept', async ({ button, page }) => {
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => session({ kind: 'pin', canAdmin: true }),
      'GET /session': () => session({ kind: 'pin', canAdmin: true }),
    });
    open();
    await typeCode();
    await fillExisting();
    await userEvent.click(await screen.findByRole('button', { name: button }));
    expect(await screen.findByText(page)).toBeVisible();
  });

  it.each([
    {
      answer: 'right',
      reply: () => session({ kind: 'pin', canAdmin: true }),
      says: 'Hall is set up',
    },
    { answer: 'wrong', reply: () => refuse(401, 'Wrong PIN.'), says: 'Wrong PIN.' },
  ])(
    'leaves neither the code nor the PIN in the mutation cache after a $answer PIN',
    async ({ reply, says }) => {
      stubApi({
        'POST /session/setup/check': () => ({ firstParent: 'existing' }),
        'POST /session/setup': reply,
      });
      const { client } = open();
      await typeCode();
      await fillExisting();
      expect(await screen.findByText(says)).toBeVisible();
      const held = JSON.stringify(
        client
          .getMutationCache()
          .getAll()
          .map((mutation) => mutation.state.variables),
      );
      expect(held).not.toContain(CODE);
      expect(held).not.toContain('1111');
    },
  );

  it('goes back to the code screen', async () => {
    let backs = 0;
    stubApi({});
    open(() => {
      backs += 1;
    });
    await userEvent.click(screen.getByRole('link', { name: 'Back' }));
    expect(backs).toBe(1);
  });
});

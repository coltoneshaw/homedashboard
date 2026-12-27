import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session, setupCheck } from '@/test/wireFixtures';
import { SetupFlow } from './SetupFlow';

// No pause between keys: each key still goes through, only the wait between them is gone.
const user = userEvent.setup({ delay: null });

const CODE = 'K7QM-3XPD-HR4T';

async function typeCode() {
  await user.type(screen.getByRole('textbox', { name: /Setup code/ }), CODE);
  await user.click(screen.getByRole('button', { name: 'Next' }));
}

function open(onBack = () => undefined) {
  return renderUi(
    <Routes>
      <Route path="/" element={<SetupFlow onBack={onBack} />} />
      <Route path="/today" element={<p>Today page</p>} />
    </Routes>,
    { surface: 'admin' },
  );
}

describe('setup guide link', () => {
  it('is on the first step and goes to the guide', () => {
    open();
    expect(screen.getByRole('link', { name: 'Setup guide' })).toHaveAttribute(
      'href',
      expect.stringContaining('docs/onboarding.md'),
    );
  });
});

async function household(name = 'The Alder House') {
  await user.type(await screen.findByRole('textbox', { name: /^Name/ }), name);
  await user.click(screen.getByRole('button', { name: 'Next' }));
}

async function you(again = '4821') {
  await user.type(await screen.findByLabelText(/Your name/), 'Alex');
  await user.type(screen.getByLabelText(/Your PIN/), '4821');
  await user.type(screen.getByLabelText(/PIN again/), again);
  await user.click(screen.getByRole('button', { name: 'Set up' }));
}

async function fillExisting(pin = '1111') {
  await user.type(await screen.findByLabelText(/Parent PIN/), pin);
  await user.type(screen.getByLabelText(/Screen name/), 'Hall');
  await user.click(screen.getByRole('button', { name: 'Set up' }));
}

const tooMany = () =>
  Response.json({ detail: 'Slow down.' }, { status: 429, headers: { 'Retry-After': '720' } });

const CODE_SENTENCE = 'That code does not work. Use the newest one the server printed.';

const NAME_SENTENCE = 'The household name needs a letter or a number.';

const householdRefusal = () =>
  refuse(422, 'validation failed', {
    errors: [{ location: 'body.householdName', message: NAME_SENTENCE }],
  });

const newHousehold = () => ({ firstParent: 'new' as const });
const parentSession = () => session({ kind: 'pin', canAdmin: true });

beforeEach(() => {
  sessionStorage.clear();
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('first time setup: the code', () => {
  it.each([
    { case: 'a household with nobody yet', firstParent: 'new' as const, heading: 'Household' },
    { case: 'a household with a parent', firstParent: 'existing' as const, heading: 'Set up' },
  ])('goes to the right step for $case', async ({ firstParent, heading }) => {
    stubApi({ 'POST /session/setup/check': () => setupCheck({ firstParent }) });
    open();
    await typeCode();
    expect(await screen.findByRole('heading', { name: heading, level: 2 })).toBeVisible();
    if (firstParent === 'new')
      expect(screen.getByText('Step 2 of 5, Household')).toBeInTheDocument();
  });

  it.each([
    {
      case: 'a code that does not work',
      answer: () => refuse(404, CODE_SENTENCE),
      says: CODE_SENTENCE,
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

  it('goes back out of setup from the code step', async () => {
    let backs = 0;
    stubApi({});
    open(() => {
      backs += 1;
    });
    await user.click(screen.getByRole('button', { name: 'Back' }));
    expect(backs).toBe(1);
  });

  it('shows no household name on the code step', () => {
    stubApi({});
    open();
    expect(screen.queryByText('The Alder House')).not.toBeInTheDocument();
  });
});

describe('first time setup: a new household', () => {
  it('sends the household, the time zone and the first parent in one call', async () => {
    vi.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions').mockReturnValue({
      timeZone: 'America/Chicago',
    } as Intl.ResolvedDateTimeFormatOptions);
    let sent: unknown;
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': ({ body }) => {
        sent = body;
        return parentSession();
      },
    });
    open();
    await typeCode();
    expect(await screen.findByRole('combobox', { name: /Time zone/ })).toHaveValue(
      'America/Chicago',
    );
    await household();
    await user.click(await screen.findByRole('radio', { name: 'Pink' }));
    await you();
    await vi.waitFor(() => {
      expect(sent).toMatchObject({
        setupCode: CODE,
        householdName: 'The Alder House',
        timezone: 'America/Chicago',
        name: 'Alex',
        color: '#ffb3d4',
        pin: '4821',
        deviceName: 'Wall',
        kind: 'wall',
      });
    });
    // On to the family: the shell takes over with the session, and the next steps follow it.
    expect(sessionStorage.getItem('onboarding.goOn')).toBe('1');
    expect(sessionStorage.getItem('claim.setupTyped')).toBeNull();
  });

  it('keeps the name, zone, first name and color in the tab, never the PIN or the code', async () => {
    stubApi({ 'POST /session/setup/check': newHousehold });
    const first = open();
    await typeCode();
    await household();
    await user.type(await screen.findByLabelText(/Your name/), 'Alex');
    await user.type(screen.getByLabelText(/Your PIN/), '4821');
    await user.type(screen.getByLabelText(/PIN again/), '4821');
    await user.click(screen.getByRole('radio', { name: 'Mint' }));
    await user.click(screen.getByRole('button', { name: 'Set up' }));
    const kept = JSON.stringify(Object.entries(sessionStorage));
    expect(kept).toContain('The Alder House');
    expect(kept).not.toMatch(/K7QM|4821/);
    first.unmount();
    open();
    await typeCode();
    expect(await screen.findByRole('textbox', { name: /^Name/ })).toHaveValue('The Alder House');
  });

  it('keeps what was typed when going back to the Household step', async () => {
    stubApi({ 'POST /session/setup/check': newHousehold });
    open();
    await typeCode();
    await household();
    await user.click(await screen.findByRole('button', { name: 'Back' }));
    expect(await screen.findByRole('textbox', { name: /^Name/ })).toHaveValue('The Alder House');
  });

  it('shows the household name top right from the You step, from what was typed', async () => {
    stubApi({ 'POST /session/setup/check': newHousehold });
    open();
    await typeCode();
    expect(screen.queryByText('The Alder House')).not.toBeInTheDocument();
    await household();
    expect(await screen.findByText('The Alder House')).toBeVisible();
  });

  it('refuses a blank name before anything is sent', async () => {
    stubApi({ 'POST /session/setup/check': newHousehold });
    open();
    await typeCode();
    await user.type(await screen.findByRole('textbox', { name: /^Name/ }), ' '.repeat(3));
    await user.click(screen.getByRole('button', { name: 'Next' }));
    expect(screen.getByRole('heading', { name: 'Household', level: 2 })).toBeVisible();
    expect(screen.queryByLabelText(/Your name/)).not.toBeInTheDocument();
  });

  it('says PINs do not match before it sends', async () => {
    let sends = 0;
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': () => {
        sends += 1;
        return parentSession();
      },
    });
    open();
    await typeCode();
    await household();
    await you('4822');
    expect(await screen.findByText('PINs do not match.')).toBeVisible();
    expect(sends).toBe(0);
  });

  it.each([
    {
      case: 'a taken color',
      answer: () => refuse(409, 'Someone else is already that color.', { type: 'color_taken' }),
      sentence: 'Someone else is already that color.',
      field: 'Your color',
    },
    {
      case: 'a name with no letter',
      answer: () => householdRefusal(),
      sentence: NAME_SENTENCE,
      field: 'Name',
    },
  ])('shows the sentence for $case under its own field', async ({ answer, sentence, field }) => {
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': answer,
    });
    open();
    await typeCode();
    await household();
    await you();
    const said = await screen.findByText(sentence);
    expect(screen.getByText(field, { selector: 'label' }).closest('div')).toContainElement(said);
    expect(screen.queryByText(CODE_SENTENCE)).not.toBeInTheDocument();
  });

  it('does not put a refusal under a field because of its words', async () => {
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': () => refuse(409, 'The color of the household is nice.'),
    });
    open();
    await typeCode();
    await household();
    await you();
    const said = await screen.findByText('The color of the household is nice.');
    expect(
      screen.getByText('Your color', { selector: 'label' }).closest('div'),
    ).not.toContainElement(said);
    expect(screen.getByText('That did not work')).toBeVisible();
  });

  it('goes back to the Household step for a refused name, and never to the code', async () => {
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': () => householdRefusal(),
    });
    open();
    await typeCode();
    await household('!!!');
    await you();
    expect(await screen.findByRole('heading', { name: 'Household', level: 2 })).toBeVisible();
    expect(screen.queryByRole('textbox', { name: /Setup code/ })).not.toBeInTheDocument();
  });

  it('does not send twice while the first try is pending', async () => {
    let sends = 0;
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': () => {
        sends += 1;
        return parentSession();
      },
    });
    open();
    await typeCode();
    await household();
    await you();
    await user.click(screen.getByRole('button', { name: 'Set up' }));
    expect(sends).toBe(1);
  });

  it('leaves neither the code nor the PIN in the mutation cache', async () => {
    stubApi({
      'POST /session/setup/check': newHousehold,
      'POST /session/setup': () => parentSession(),
    });
    const { client } = open();
    await typeCode();
    await household();
    await you();
    await vi.waitFor(() => {
      expect(sessionStorage.getItem('onboarding.goOn')).toBe('1');
    });
    // A gcTime of 0 drops a finished mutation on the next turn of the event loop.
    await vi.waitFor(() => {
      const held = JSON.stringify(
        client
          .getMutationCache()
          .getAll()
          .map((mutation) => mutation.state.variables),
      );
      expect(held).not.toContain(CODE);
      expect(held).not.toContain('4821');
    });
  });
});

describe('first time setup: a household that has a parent', () => {
  it.each([
    { case: 'four digits', pin: '1111' },
    { case: 'a short one', pin: '11' },
    { case: 'nine digits', pin: '123456789' },
  ])('sends no name for an existing parent, and says Wrong PIN: $case', async ({ pin }) => {
    const sent: unknown[] = [];
    stubApi({
      'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }),
      'POST /session/setup': ({ body }) => {
        sent.push(body);
        return refuse(401, 'Wrong PIN.');
      },
    });
    open();
    await typeCode();
    await fillExisting(pin);
    expect(await screen.findByText('Wrong PIN.')).toBeVisible();
    expect(sent).toEqual([{ setupCode: CODE, pin, deviceName: 'Hall', kind: 'wall' }]);
    expect(screen.getByLabelText(/Parent PIN/)).toHaveValue('');
  });

  it('offers a new code, and no retry, after five wrong PINs', async () => {
    let tries = 0;
    stubApi({
      'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }),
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
      await user.clear(screen.getByLabelText(/Screen name/));
    }
    expect(await screen.findByText(/A new one prints in the server log on the hour/)).toBeVisible();
    expect(tries).toBe(5);
    await user.click(screen.getByRole('button', { name: 'Get a new code' }));
    expect(screen.getByRole('textbox', { name: /Setup code/ })).toHaveValue('');
  });

  it.each([
    { case: 'a 429', answer: () => tooMany() },
    { case: 'a 404', answer: () => refuse(404, 'That code does not work.') },
  ])('treats $case on the finish step as a dead code', async ({ answer }) => {
    stubApi({
      'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }),
      'POST /session/setup': answer,
    });
    open();
    await typeCode();
    await fillExisting();
    expect(await screen.findByText(/A new one prints in the server log on the hour/)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Get a new code' })).toBeVisible();
  });

  it.each([
    { case: 'letters', pin: 'abcd' },
    { case: 'a letter among digits', pin: '11a1' },
  ])('says what is wrong with $case', async ({ pin }) => {
    stubApi({ 'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }) });
    open();
    await typeCode();
    await user.type(await screen.findByLabelText(/Parent PIN/), pin);
    await user.type(screen.getByLabelText(/Screen name/), 'Hall');
    await user.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Digits only.')).toBeVisible();
  });

  it.each([
    { case: 'a phone', width: 390, height: 844, picked: 'Phone' },
    { case: 'a phone held sideways', width: 844, height: 390, picked: 'Phone' },
    { case: 'a tablet', width: 768, height: 1024, picked: 'Wall or tablet' },
    { case: 'a wall', width: 2560, height: 1440, picked: 'Wall or tablet' },
    { case: 'a screen that gives no size', width: 0, height: 0, picked: 'Wall or tablet' },
  ])('starts What it is as $picked on $case', async ({ width, height, picked }) => {
    vi.spyOn(globalThis.screen, 'width', 'get').mockReturnValue(width);
    vi.spyOn(globalThis.screen, 'height', 'get').mockReturnValue(height);
    stubApi({ 'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }) });
    open();
    await typeCode();
    expect(await screen.findByRole('radio', { name: picked })).toBeChecked();
  });

  it('is set up and on the wall once the session is kept', async () => {
    stubApi({
      'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }),
      'POST /session/setup': () => parentSession(),
      'GET /session': () => parentSession(),
    });
    open();
    await typeCode();
    await fillExisting();
    expect(await screen.findByText('Today page')).toBeVisible();
  });

  it('still works when storage throws', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('off');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('off');
    });
    stubApi({ 'POST /session/setup/check': () => setupCheck({ firstParent: 'existing' }) });
    open();
    await typeCode();
    expect(await screen.findByLabelText(/Parent PIN/)).toBeVisible();
  });
});

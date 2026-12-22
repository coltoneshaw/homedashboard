import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { SetupFlow } from './SetupFlow';

const CODE = 'K7QM-3XPD-HR4T';

async function typeCode(code = CODE) {
  await userEvent.type(screen.getByRole('textbox', { name: /Setup code/ }), code);
  await userEvent.click(screen.getByRole('button', { name: 'Next' }));
}

function open(onBack = () => undefined) {
  renderUi(<SetupFlow onBack={onBack} />, { surface: 'admin' });
}

const tooMany = (seconds: string) =>
  Response.json({ detail: 'Slow down.' }, { status: 429, headers: { 'Retry-After': seconds } });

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
      says: 'That code does not work.',
    },
    {
      case: 'too many tries',
      answer: () => tooMany('720'),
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
    await userEvent.type(await screen.findByLabelText(/Your name/), 'Colton');
    await userEvent.type(screen.getByLabelText(/Your PIN/), '4821');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Kitchen wall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText('Kitchen wall is set up')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Add a device' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Open the wall' })).toBeVisible();
    expect(sent).toEqual({
      setupCode: CODE,
      name: 'Colton',
      pin: '4821',
      deviceName: 'Kitchen wall',
      kind: 'wall',
    });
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

  it('says to get a new code once the server has killed this one', async () => {
    stubApi({
      'POST /session/setup/check': () => ({ firstParent: 'existing' }),
      'POST /session/setup': () => refuse(404, 'That code does not work.'),
    });
    open();
    await typeCode();
    await userEvent.type(await screen.findByLabelText(/Parent PIN/), '1111');
    await userEvent.type(screen.getByLabelText(/Screen name/), 'Hall');
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }));
    expect(await screen.findByText(/Get a new one from the server log/)).toBeVisible();
    expect(screen.getByRole('textbox', { name: /Setup code/ })).toBeVisible();
  });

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

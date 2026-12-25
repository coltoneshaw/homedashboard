import { QueryClient } from '@tanstack/react-query';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { device, deviceList, person, personDetail, session, settings } from '@/test/wireFixtures';
import { OnboardingFlow } from './OnboardingFlow';

const alex = person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent' });
const jo = person({ id: 2, name: 'Jo', color: '#ffb3d4', role: 'parent' });

function parent(step: 'household' | 'family' | 'screen', extra = {}) {
  return session({
    kind: 'pin',
    role: 'parent',
    personId: 1,
    canAdmin: true,
    onboardingStep: step,
    onboardingPending: true,
    householdName: 'The Alder House',
    ...extra,
  });
}

function open(step: 'household' | 'family' | 'screen', onLater = () => undefined) {
  return renderUi(<OnboardingFlow session={parent(step)} onLater={onLater} />, {
    surface: 'admin',
  });
}

beforeEach(() => {
  sessionStorage.clear();
  sessionStorage.setItem('onboarding.goOn', '1');
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('Finish setting up', () => {
  it.each([
    { step: 'household' as const, marks: ['Next', 'Not yet', 'Not yet', 'Not yet'] },
    { step: 'family' as const, marks: ['Done', 'Done', 'Next', 'Not yet'] },
    { step: 'screen' as const, marks: ['Done', 'Done', 'Done', 'Next'] },
  ])('at $step marks what is done and what is next', ({ step, marks }) => {
    sessionStorage.clear();
    open(step);
    expect(screen.getByRole('heading', { name: 'Finish setting up' })).toBeVisible();
    const rows = ['Household', 'You', 'Family', 'This screen'].map((label) =>
      within(screen.getByText(label).closest('div') as HTMLElement),
    );
    expect(rows.map((row, index) => row.getByText(marks[index] ?? ''))).toHaveLength(4);
  });

  it('Later hands back to the wall and keeps setup pending', async () => {
    sessionStorage.clear();
    let later = 0;
    stubApi({});
    open('family', () => {
      later += 1;
    });
    await userEvent.click(screen.getByRole('button', { name: 'Later' }));
    expect(later).toBe(1);
  });

  it('Continue opens the step that is next', async () => {
    sessionStorage.clear();
    stubApi({ 'GET /people': () => ({ people: [alex] }) });
    open('family');
    await userEvent.click(screen.getByRole('button', { name: 'Continue' }));
    expect(await screen.findByRole('heading', { name: 'Family', level: 2 })).toBeVisible();
  });
});

describe('Household, after sign-in', () => {
  it('saves the name and zone and moves on to the family', async () => {
    let sent: unknown;
    stubApi({
      'PUT /settings': ({ body }) => {
        sent = body;
        return settings();
      },
    });
    renderUi(
      <OnboardingFlow
        session={parent('household', { householdName: undefined })}
        onLater={() => undefined}
      />,
      {
        surface: 'admin',
      },
    );
    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'The Alder House');
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    await vi.waitFor(() => {
      expect(sent).toMatchObject({ householdName: 'The Alder House', onboardingStep: 'family' });
    });
  });

  it('puts the server sentence for a bad name under the name', async () => {
    stubApi({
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
    renderUi(
      <OnboardingFlow
        session={parent('household', { householdName: undefined })}
        onLater={() => undefined}
      />,
      {
        surface: 'admin',
      },
    );
    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), '!!');
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(await screen.findByText('The household name needs a letter or a number.')).toBeVisible();
  });
});

describe('Family', () => {
  it('shows who is added, with you marked, and Skip while only you are there', async () => {
    stubApi({ 'GET /people': () => ({ people: [alex] }) });
    open('family');
    expect(await screen.findByText('Alex (you)')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Skip' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Next' })).not.toBeInTheDocument();
  });

  it('shows Next, not Skip, once someone is added', async () => {
    stubApi({ 'GET /people': () => ({ people: [alex, jo] }) });
    open('family');
    expect(await screen.findByText('Jo')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Next' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Skip' })).not.toBeInTheDocument();
  });

  it.each([
    { press: 'Skip', people: [alex] },
    { press: 'Next', people: [alex, jo] },
  ])('$press moves on to This screen', async ({ press, people }) => {
    const sent: unknown[] = [];
    stubApi({
      'GET /people': () => ({ people }),
      'PUT /settings': ({ body }) => {
        sent.push(body);
        return settings();
      },
    });
    open('family');
    await userEvent.click(await screen.findByRole('button', { name: press }));
    await vi.waitFor(() => {
      expect(sent).toEqual([{ onboardingStep: 'screen' }]);
    });
  });

  it('Back moves to Household', async () => {
    const sent: unknown[] = [];
    stubApi({
      'GET /people': () => ({ people: [alex] }),
      'PUT /settings': ({ body }) => {
        sent.push(body);
        return settings();
      },
    });
    open('family');
    await userEvent.click(await screen.findByRole('button', { name: 'Back' }));
    await vi.waitFor(() => {
      expect(sent).toEqual([{ onboardingStep: 'household' }]);
    });
  });

  it('adds a parent with a PIN one at a time, and the first free color', async () => {
    let added: unknown;
    let pin: unknown;
    stubApi({
      'GET /people': () => ({ people: [alex] }),
      'POST /people': ({ body }) => {
        added = body;
        return personDetail({ id: 2, name: 'Jo' });
      },
      'PUT /people/{id}/pin': ({ body, path }) => {
        pin = { body, path };
      },
    });
    open('family');
    expect(await screen.findByRole('radio', { name: 'Sky, taken by Alex' })).not.toBeChecked();
    expect(screen.getByRole('radio', { name: 'Pink' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Parent' })).toBeChecked();
    await userEvent.type(screen.getByRole('textbox', { name: /^Name/ }), 'Jo');
    await userEvent.type(screen.getByLabelText(/PIN/), '4321');
    await userEvent.click(screen.getByRole('button', { name: 'Add' }));
    await vi.waitFor(() => {
      expect(added).toMatchObject({
        name: 'Jo',
        initial: 'J',
        color: '#ffb3d4',
        role: 'parent',
        active: true,
      });
      expect(pin).toEqual({ body: { pin: '4321' }, path: { id: '2' } });
    });
  });

  it('starts as Kid once there are two parents, with no PIN', async () => {
    stubApi({ 'GET /people': () => ({ people: [alex, jo] }) });
    open('family');
    await screen.findByText('Jo');
    expect(screen.getByRole('radio', { name: 'Kid' })).toBeChecked();
    expect(screen.queryByLabelText(/PIN/)).not.toBeInTheDocument();
  });

  it('folds the form after two are added, and Add another opens it', async () => {
    stubApi({
      'GET /people': () => ({
        people: [alex, jo, person({ id: 3, name: 'Fi', color: '#9be7b8', role: 'kid' })],
      }),
    });
    open('family');
    await screen.findByText('Fi');
    expect(screen.queryByRole('textbox', { name: /^Name/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Add another' }));
    expect(screen.getByRole('textbox', { name: /^Name/ })).toBeVisible();
  });

  it('says a taken name under Name', async () => {
    stubApi({
      'GET /people': () => ({ people: [alex] }),
      'POST /people': () => refuse(409, 'Someone already has that name.', { type: 'name_taken' }),
    });
    open('family');
    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Alex');
    await userEvent.click(screen.getByRole('button', { name: 'Add' }));
    const said = await screen.findByText('Someone already has that name.');
    expect(screen.getByText('Name', { selector: 'label' }).closest('div')).toContainElement(said);
  });

  it.each<{
    case: string;
    add: () => Response | ReturnType<typeof personDetail>;
    savePin: () => Response | undefined;
  }>([
    {
      case: 'a person added',
      add: () => personDetail({ id: 2, name: 'Jo' }),
      savePin: () => undefined,
    },
    {
      case: 'a refused add',
      add: () => refuse(409, 'Someone already has that name.', { type: 'name_taken' }),
      savePin: () => undefined,
    },
    {
      case: 'a refused PIN',
      add: () => personDetail({ id: 2, name: 'Jo' }),
      savePin: () => refuse(422, 'A PIN is 4 to 8 digits.'),
    },
  ])('keeps the PIN out of memory after $case', async ({ add, savePin }) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    stubApi({
      'GET /people': () => ({ people: [alex] }),
      'POST /people': add,
      'PUT /people/{id}/pin': savePin,
    });
    renderUi(<OnboardingFlow session={parent('family')} onLater={() => undefined} />, {
      surface: 'admin',
      client,
    });
    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Jo');
    await userEvent.type(screen.getByLabelText(/PIN/), '4321');
    await userEvent.click(screen.getByRole('button', { name: 'Add' }));
    await vi.waitFor(() => {
      expect(client.isMutating()).toBe(0);
      expect(screen.getByRole('button', { name: 'Add' })).toBeEnabled();
    });
    // No mutation still holds the PIN, and the field is empty.
    const kept = client
      .getMutationCache()
      .getAll()
      .map((mutation) => JSON.stringify(mutation.state.variables));
    expect(kept.join(' ')).not.toContain('4321');
    const field = screen.queryByLabelText(/PIN/);
    if (field) expect(field).toHaveValue('');
  });

  it('ends a failed read in words and Try again', async () => {
    let reads = 0;
    stubApi({
      'GET /people': () => {
        reads += 1;
        return reads === 1 ? refuse(500, 'The server had a problem.') : { people: [alex] };
      },
    });
    open('family');
    expect(await screen.findByText('Could not load the family')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Alex (you)')).toBeVisible();
  });
});

describe('This screen', () => {
  it("starts with this screen's name and kind, and saves a change", async () => {
    let sent: unknown;
    stubApi({
      'GET /devices': () =>
        deviceList({ devices: [device({ id: 1, name: 'Wall', kind: 'wall' })] }),
      'PUT /devices/{id}': ({ body }) => {
        sent = body;
        return device();
      },
    });
    open('screen');
    const name = await screen.findByRole('textbox', { name: /^Name/ });
    expect(name).toHaveValue('Wall');
    expect(screen.getByRole('radio', { name: 'Wall or tablet' })).toBeChecked();
    await userEvent.clear(name);
    await userEvent.type(name, 'Kitchen');
    await userEvent.click(screen.getByRole('radio', { name: 'Phone' }));
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    await vi.waitFor(() => {
      expect(sent).toMatchObject({ name: 'Kitchen', kind: 'browser' });
    });
  });

  it('says another screen has the name under Name', async () => {
    stubApi({
      'GET /devices': () => deviceList({ devices: [device({ id: 1, name: 'Wall' })] }),
      'PUT /devices/{id}': () =>
        refuse(409, 'Another screen already has that name.', { type: 'device_name_taken' }),
    });
    open('screen');
    await screen.findByRole('textbox', { name: /^Name/ });
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(await screen.findByText('Another screen already has that name.')).toBeVisible();
  });

  it('goes on to Done once saved, and Open the wall marks setup done', async () => {
    const sent: unknown[] = [];
    stubApi({
      'GET /devices': () => deviceList({ devices: [device({ id: 1, name: 'Wall' })] }),
      'PUT /devices/{id}': () => device(),
      'PUT /settings': ({ body }) => {
        sent.push(body);
        return settings();
      },
    });
    open('screen');
    await screen.findByRole('textbox', { name: /^Name/ });
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(await screen.findByRole('heading', { name: 'The Alder House is set up' })).toBeVisible();
    expect(screen.getByText('Tap your face on the wall to sign in.')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Open the wall' }));
    await vi.waitFor(() => {
      expect(sent).toEqual([{ onboardingStep: 'done' }]);
    });
  });
});

describe('Done', () => {
  it.each([
    {
      case: 'a refusal',
      answer: () => refuse(500, 'The server had a problem.'),
      says: 'The server had a problem.',
      button: 'Try again',
    },
    {
      case: 'a finished setup',
      answer: () =>
        refuse(409, 'Setup is finished and stays finished.', { type: 'onboarding_done' }),
      says: undefined,
      button: 'Open the wall',
    },
  ])('on $case', async ({ answer, says, button }) => {
    stubApi({
      'GET /devices': () => deviceList({ devices: [device({ id: 1, name: 'Wall' })] }),
      'PUT /devices/{id}': () => device(),
      'PUT /settings': answer,
    });
    open('screen');
    await screen.findByRole('textbox', { name: /^Name/ });
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Open the wall' }));
    expect(await screen.findByRole('button', { name: button })).toBeVisible();
    if (says) expect(screen.getByText(says)).toBeVisible();
    else
      expect(screen.queryByText('Setup is finished and stays finished.')).not.toBeInTheDocument();
  });
});

import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MantineProvider } from '@mantine/core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { personList, session } from '@/test/wireFixtures';
import { SessionProvider } from './SessionProvider';
import { StepUpProvider } from './StepUpProvider';
import type { StepUpTarget } from './stepUpContext';
import { useStepUp } from './useStepUp';

interface AskProperties {
  target: StepUpTarget;
}

function Ask({ target }: AskProperties) {
  const stepUp = useStepUp();
  const [result, setResult] = useState('not asked');
  return (
    <>
      <button
        type="button"
        onClick={() => {
          void (async () => {
            setResult(await stepUp(target));
          })();
        }}
      >
        Open Admin
      </button>
      <p>Result: {result}</p>
    </>
  );
}

const PARENT: StepUpTarget = { role: 'parent' };

async function enter(pin: string) {
  const dialog = screen.getByRole('dialog');
  for (const digit of pin) {
    await userEvent.click(within(dialog).getByRole('button', { name: digit }));
  }
  await userEvent.click(within(dialog).getByRole('button', { name: 'Unlock' }));
}

describe('StepUpProvider', () => {
  it('answers at once when a parent is already unlocked', async () => {
    stubApi();
    renderUi(<Ask target={PARENT} />, {
      session: { kind: 'pin', personId: 1, role: 'parent', canAdmin: true },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    expect(await screen.findByText('Result: unlocked')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('asks which parent, takes the PIN, and unlocks', async () => {
    const bodies: unknown[] = [];
    stubApi({
      'POST /api/v1/session/pin': ({ body }) => {
        bodies.push(body);
        return json(session({ kind: 'pin', personId: 2, role: 'parent', canAdmin: true }));
      },
    });
    renderUi(<Ask target={PARENT} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));

    const dialog = await screen.findByRole('dialog', { name: 'Parents only' });
    expect(await within(dialog).findByText('Who is unlocking?')).toBeInTheDocument();
    // Only the parents are offered.
    expect(within(dialog).queryByRole('button', { name: 'Philip' })).not.toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Haley' }));
    expect(within(dialog).getByText('Haley, enter your PIN')).toBeInTheDocument();

    await enter('2468');
    expect(await screen.findByText('Result: unlocked')).toBeInTheDocument();
    expect(bodies).toEqual([{ personId: 2, pin: '2468' }]);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('goes straight to the pad when only one parent has a PIN', async () => {
    const family = personList();
    stubApi({
      'GET /api/v1/people': () =>
        json({
          people: family.people.map((person) =>
            person.name === 'Haley' ? { ...person, hasPin: false } : person,
          ),
        }),
    });
    renderUi(<Ask target={PARENT} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    expect(await screen.findByText('Colton, enter your PIN')).toBeInTheDocument();
  });

  it("shows the server's sentence after a wrong PIN and lets them try again", async () => {
    stubApi({
      'POST /api/v1/session/pin': () =>
        json({ title: 'Unauthorized', detail: 'Wrong PIN. 4 tries left.' }, 401),
    });
    renderUi(<Ask target={PARENT} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Colton' }));
    await enter('0000');

    expect(await screen.findByRole('alert')).toHaveTextContent('Wrong PIN. 4 tries left.');
    expect(screen.getByRole('button', { name: '1' })).toBeEnabled();
    expect(screen.getByText('Result: not asked')).toBeInTheDocument();
  });

  it('shows the lockout sentence and stops taking digits', async () => {
    stubApi({
      'POST /api/v1/session/pin': () =>
        json(
          { title: 'Too Many Requests', detail: 'Too many tries. Try again in 5 minutes.' },
          429,
        ),
    });
    renderUi(<Ask target={PARENT} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Colton' }));
    await enter('0000');

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Too many tries. Try again in 5 minutes.',
    );
    expect(screen.getByRole('button', { name: '1' })).toBeDisabled();
  });

  it('answers dismissed when the pad is closed', async () => {
    stubApi();
    renderUi(<Ask target={PARENT} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Colton' }));
    await userEvent.click(screen.getByRole('button', { name: 'Not now' }));

    expect(await screen.findByText('Result: dismissed')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('asks one particular person for their own PIN', async () => {
    const bodies: unknown[] = [];
    stubApi({
      'POST /api/v1/session/pin': ({ body }) => {
        bodies.push(body);
        return json(session({ kind: 'pin', personId: 2, role: 'parent', canAdmin: true }));
      },
    });
    // Colton is unlocked, but this is Haley's.
    renderUi(<Ask target={{ personId: 2 }} />, {
      session: { kind: 'pin', personId: 1, role: 'parent', canAdmin: true },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    expect(await screen.findByRole('dialog', { name: 'Enter your PIN' })).toBeInTheDocument();
    expect(await screen.findByText('Haley, enter your PIN')).toBeInTheDocument();

    await enter('2468');
    expect(await screen.findByText('Result: unlocked')).toBeInTheDocument();
    expect(bodies).toEqual([{ personId: 2, pin: '2468' }]);
  });

  it('says so when that person has no PIN', async () => {
    stubApi();
    renderUi(<Ask target={{ personId: 3 }} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    expect(
      await screen.findByText(
        'There is no PIN for this yet. A parent can set one in Admin, under People.',
      ),
    ).toBeInTheDocument();
  });

  it('says so, plainly, when this sign-in has no device a PIN could unlock', async () => {
    stubApi();
    // A kid signed in through SSO on their own laptop: no enrolled device.
    const {
      deviceId: _id,
      deviceName: _name,
      deviceKind: _kind,
      ...kidOnSso
    } = session({ kind: 'sso', personId: 3, role: 'kid' });
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={client}>
        <MantineProvider env="test">
          <SessionProvider initial={kidOnSso}>
            <StepUpProvider variant="admin">
              <Ask target={PARENT} />
            </StepUpProvider>
          </SessionProvider>
        </MantineProvider>
      </QueryClientProvider>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Open Admin' }));
    const dialog = await screen.findByRole('dialog', { name: 'Parents only' });
    expect(dialog).toHaveTextContent('This sign-in cannot unlock that here. Ask a parent.');
    expect(within(dialog).queryByRole('button', { name: '1' })).not.toBeInTheDocument();
  });
});

import { Button, Text } from '@mantine/core';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { createSampleStore } from '@/lib/sampleStore';
import { PageBar } from '@/shared/ds';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { Screen } from './Screen';
import { useRaiseNotice } from './useNotices';

const jar = createSampleStore(0);

/**
A screen with one change that goes to the server and one that stays in the browser.
*/
function Page() {
  const raise = useRaiseNotice();
  const cookies = jar.useValue();
  return (
    <Screen active="/today" header={<PageBar title="Today" />}>
      <Button
        onClick={() => {
          raise.mutate({
            type: 'house.garage',
            kind: 'standing',
            level: 'attention',
            title: 'Open',
          });
        }}
      >
        Say the garage is open
      </Button>
      <Button
        onClick={() => {
          jar.change((count) => count + 1);
        }}
      >
        Take a cookie
      </Button>
      <Text>{`${String(cookies)} cookies taken`}</Text>
      {raise.error ? <Text role="alert">{raise.error.message}</Text> : null}
    </Screen>
  );
}

/**
A server that keeps the lock the way the real one does: a locked screen
takes a change only while a parent is signed in.
*/
function wallServer({ isLocked = false } = {}) {
  const wall = { isLocked, isParent: false };
  const log: string[] = [];
  const who = () =>
    session({
      isLocked: wall.isLocked,
      ...(wall.isParent && { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    });
  stubApi({
    'GET /api/v1/session': () => json(who()),
    'GET /api/v1/themes': () => json({ active: 'everyday', shown: '', themes: [] }),
    'GET /api/v1/modules': () => json({ modules: [] }),
    'GET /api/v1/notices': () => json({ notices: [] }),
    'GET /api/v1/people': () =>
      json({
        people: [
          { id: 1, name: 'Colton', color: '#9ec9ff', role: 'parent', hasPin: true, leftCount: 0 },
          { id: 3, name: 'Philip', color: '#9be7b8', role: 'kid', hasPin: true, leftCount: 0 },
        ],
      }),
    'POST /api/v1/session/pin': () => {
      wall.isParent = true;
      log.push('pin');
      return json(who());
    },
    'DELETE /api/v1/session/pin': () => {
      wall.isParent = false;
      log.push('left');
      return new Response(null, { status: 204 });
    },
    'PUT /api/v1/session/lock': (body) => {
      if (!wall.isParent) return json({ title: 'Forbidden', detail: 'This needs a parent.' }, 403);
      wall.isLocked = (body as { isLocked: boolean }).isLocked;
      log.push(wall.isLocked ? 'locked' : 'unlocked');
      return json(who());
    },
    'POST /api/v1/notices': () => {
      if (wall.isLocked && !wall.isParent) {
        log.push('refused');
        return json(
          { title: 'Locked', detail: "This screen is locked. It needs a parent's PIN." },
          423,
        );
      }
      log.push('raised');
      return json({ id: 1 });
    },
  });
  return { wall, log };
}

async function tapPin() {
  const gate = within(await screen.findByRole('dialog'));
  // Only the grown-ups are offered.
  await userEvent.click(await gate.findByRole('button', { name: /Colton/ }));
  expect(gate.queryByText('Philip')).not.toBeInTheDocument();
  for (const digit of '1234') {
    await userEvent.click(await gate.findByRole('button', { name: digit }));
  }
}

describe('kid lock', () => {
  it('has no button on a screen that is not enrolled', () => {
    renderUi(<Page />, { route: '/today' });
    expect(screen.queryByRole('button', { name: /this screen/ })).not.toBeInTheDocument();
  });

  it('locks with a parent PIN, and unlocks only with one again', async () => {
    const server = wallServer();
    renderUi(<Page />, { route: '/today' });
    await userEvent.click(await screen.findByRole('button', { name: 'Lock this screen' }));
    await tapPin();
    const button = await screen.findByRole('button', { name: 'Locked. Unlock this screen' });
    expect(button).toHaveAttribute('aria-pressed', 'true');
    // It cannot be tapped again until the parent has been signed out.
    await waitFor(() => {
      expect(button).toBeEnabled();
    });
    // The parent is not left signed in on a wall they just locked.
    expect(server.log).toEqual(['pin', 'locked', 'left']);

    await userEvent.click(button);
    await tapPin();
    expect(await screen.findByRole('button', { name: 'Lock this screen' })).toBeVisible();
    expect(server.log).toEqual(['pin', 'locked', 'left', 'pin', 'unlocked', 'left']);
  });

  it('asks for a parent PIN for a change, makes it, and asks again for the next', async () => {
    const server = wallServer({ isLocked: true });
    renderUi(<Page />, { route: '/today' });
    await screen.findByRole('button', { name: 'Locked. Unlock this screen' });

    await userEvent.click(screen.getByRole('button', { name: 'Say the garage is open' }));
    await tapPin();
    await waitFor(() => {
      expect(server.log).toEqual(['refused', 'pin', 'raised', 'left']);
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    // Still locked, and the next change is refused until a PIN is tapped again.
    expect(server.wall).toEqual({ isLocked: true, isParent: false });
    await userEvent.click(screen.getByRole('button', { name: 'Say the garage is open' }));
    expect(await screen.findByRole('dialog')).toBeVisible();
  });

  it('does not make the change when nobody taps a PIN', async () => {
    const server = wallServer({ isLocked: true });
    renderUi(<Page />, { route: '/today' });
    await screen.findByRole('button', { name: 'Locked. Unlock this screen' });
    await userEvent.click(screen.getByRole('button', { name: 'Say the garage is open' }));
    expect(await screen.findByRole('dialog')).toBeVisible();
    await userEvent.keyboard('{Escape}');
    expect(await screen.findByRole('alert')).toHaveTextContent('This screen is locked');
    expect(server.log).toEqual(['refused']);
  });

  it('holds a change that never reaches the server, too', async () => {
    const server = wallServer({ isLocked: true });
    renderUi(<Page />, { route: '/today' });
    await screen.findByRole('button', { name: 'Locked. Unlock this screen' });
    await userEvent.click(screen.getByRole('button', { name: 'Take a cookie' }));
    expect(screen.getByText('0 cookies taken')).toBeVisible();
    await tapPin();
    expect(await screen.findByText('1 cookies taken')).toBeVisible();
    await waitFor(() => {
      expect(server.log).toEqual(['pin', 'left']);
    });
  });
});

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MadeBoard } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { madeBoard, moduleList, session } from '@/test/wireFixtures';
import { Screen } from './Screen';

const made = (count: number): MadeBoard[] =>
  Array.from({ length: count }, (_, index) => ({
    key: `b${String(index)}`,
    name: `Board ${String(index)}`,
    madeAt: '2026-12-20T10:00:00Z',
  }));

function draw(who: ReturnType<typeof session>, boards: MadeBoard[], sent: unknown[] = []) {
  stubApi({
    'GET /session': () => who,
    'GET /modules': () => moduleList(),
    'GET /made-boards': () => ({ boards }),
    'POST /made-boards': ({ body }) => {
      sent.push(body);
      return madeBoard({ key: 'new', name: body.name, madeAt: '2026-12-20T10:00:00Z' });
    },
  });
  renderUi(
    <Screen active="/today" header={<h1>Today</h1>}>
      <p>The page</p>
    </Screen>,
    { route: '/today' },
  );
}

const parentSession = session({ kind: 'pin', personId: 1, canAdmin: true });

async function openMore() {
  const dock = await screen.findByRole('navigation', { name: 'Screens' });
  await within(dock).findByRole('link', { name: /Board 0/ }, { timeout: 5000 });
  await userEvent.click(within(dock).getByRole('button', { name: /More/ }));
}

describe('the dock and the boards a parent made', () => {
  it.each([
    ['a parent', parentSession, true],
    ['an enrolled wall nobody is signed in at', session({ kind: 'device', canAdmin: false }), true],
    ['a kid', session({ kind: 'pin', personId: 3, canAdmin: false }), false],
    ['a screen nobody enrolled', session({ kind: 'none', authenticated: false }), false],
  ])('offers %s New board, under More, only if they may make one', async (_who, who, isOffered) => {
    draw(who, made(1));
    const dock = await screen.findByRole('navigation', { name: 'Screens' });
    await within(dock).findByRole('link', { name: /Board 0/ }, { timeout: 5000 });
    expect(within(dock).queryByRole('button', { name: /New board/ })).not.toBeInTheDocument();
    await userEvent.click(within(dock).getByRole('button', { name: /More/ }));
    if (!isOffered) {
      expect(await screen.findByRole('link', { name: 'People' })).toBeVisible();
      expect(screen.queryByRole('button', { name: /New board/ })).not.toBeInTheDocument();
      return;
    }
    expect(await screen.findByRole('button', { name: /New board/ })).toBeVisible();
  });

  it('names three boards and keeps the rest under More', async () => {
    draw(session({ kind: 'none', authenticated: false }), made(5));
    const dock = await screen.findByRole('navigation', { name: 'Screens' });
    // The dock is drawn again once the server's list of pages is in.
    await waitFor(() => {
      expect(within(dock).getByRole('link', { name: /Board 2/ })).toBeInTheDocument();
    });
    expect(within(dock).queryByRole('link', { name: /Board 3/ })).not.toBeInTheDocument();
    await userEvent.click(within(dock).getByRole('button', { name: /More/ }));
    expect(await screen.findByRole('link', { name: /Board 4/ })).toBeInTheDocument();
  });

  it('makes a board from a name and who sees it', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    draw(parentSession, made(1), sent);
    await openMore();
    await user.click(await screen.findByRole('button', { name: /New board/ }));
    await user.type(await screen.findByRole('textbox', { name: /Name/ }), 'Garage');
    await user.click(screen.getByRole('button', { name: 'Make the board' }));
    await waitFor(() => {
      expect(sent).toEqual([{ name: 'Garage', everyone: false }]);
    });
  });

  it('asks a parent for the PIN on an enrolled wall before the form', async () => {
    const user = userEvent.setup();
    draw(session({ kind: 'device', canAdmin: false }), made(1));
    await openMore();
    await user.click(await screen.findByRole('button', { name: /New board/ }));
    expect(await screen.findByRole('dialog', { name: "A parent's PIN" })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Make the board' })).not.toBeInTheDocument();
  });

  it("shows the server's words when it refuses, and not again once the form is reopened", async () => {
    const user = userEvent.setup();
    stubApi({
      'GET /session': () => parentSession,
      'GET /modules': () => moduleList(),
      'GET /made-boards': () => ({ boards: made(1) }),
      'POST /made-boards': () =>
        refuse(409, 'Too many boards have a name like that. Pick a different name.'),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    await openMore();
    await user.click(await screen.findByRole('button', { name: /New board/ }));
    await user.type(await screen.findByRole('textbox', { name: /Name/ }), 'Board 0');
    await user.click(screen.getByRole('button', { name: 'Make the board' }));
    expect(
      await screen.findByText('Too many boards have a name like that. Pick a different name.'),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    await openMore();
    await user.click(await screen.findByRole('button', { name: /New board/ }));
    await screen.findByRole('textbox', { name: /Name/ });
    expect(screen.queryByText(/already a board/)).not.toBeInTheDocument();
  });
});

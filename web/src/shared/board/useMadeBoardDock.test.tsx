import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { MadeBoard } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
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
    'GET /modules': () => ({ modules: [] }),
    'GET /made-boards': () => ({ boards }),
    'POST /made-boards': ({ body }) => {
      sent.push(body);
      return { key: 'new', name: body.name, madeAt: '2026-12-20T10:00:00Z' };
    },
  });
  renderUi(
    <Screen active="/today" header={<h1>Today</h1>}>
      <p>The page</p>
    </Screen>,
    { route: '/today' },
  );
}

describe('the dock and the boards a parent made', () => {
  it.each([
    ['a parent', session({ kind: 'pin', personId: 1, canAdmin: true }), true],
    ['a kid', session({ kind: 'pin', personId: 3, canAdmin: false }), false],
    ['nobody on a pad', session({ kind: 'none', authenticated: false }), false],
  ])('shows %s New board only if they may make one', async (_who, who, isOffered) => {
    draw(who, made(1));
    const dock = await screen.findByRole('navigation', { name: 'Screens' });
    await within(dock).findByRole('link', { name: /Board 0/ }, { timeout: 5000 });
    if (isOffered) expect(within(dock).getByRole('button', { name: /New board/ })).toBeVisible();
    else expect(within(dock).queryByRole('button', { name: /New board/ })).not.toBeInTheDocument();
  });

  it('names three boards and keeps the rest under More', async () => {
    draw(session({ kind: 'none', authenticated: false }), made(5));
    const dock = await screen.findByRole('navigation', { name: 'Screens' });
    expect(await within(dock).findByRole('link', { name: /Board 2/ })).toBeInTheDocument();
    expect(within(dock).queryByRole('link', { name: /Board 3/ })).not.toBeInTheDocument();
    await userEvent.click(within(dock).getByRole('button', { name: /More/ }));
    expect(await screen.findByRole('link', { name: /Board 4/ })).toBeInTheDocument();
  });

  it('makes a board from a name and who sees it', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    draw(session({ kind: 'pin', personId: 1, canAdmin: true }), [], sent);
    await user.click(await screen.findByRole('button', { name: /New board/ }));
    await user.type(await screen.findByRole('textbox', { name: /Name/ }), 'Garage');
    await user.click(screen.getByRole('button', { name: 'Make the board' }));
    await screen.findByRole('button', { name: /New board/ });
    expect(sent).toEqual([{ name: 'Garage', everyone: false }]);
  });
});

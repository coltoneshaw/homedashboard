import { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { Notice } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { away, notice, session } from '@/test/wireFixtures';
import { AwayButton } from '../AwayButton';
import { AwayScreen } from './AwayScreen';

const awayWall = session({ away: true, deviceKind: 'wall' });

function urgent(id: number, title: string): Notice {
  return notice({
    id,
    type: 'system.test',
    module: 'system',
    subject: '',
    kind: 'standing',
    level: 'urgent',
    title,
    detail: '',
    count: 1,
    createdAt: '2026-12-26T09:00:00Z',
  });
}

async function tapPin(pin: string) {
  const pad = await screen.findByRole('dialog');
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
  await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
}

describe('AwayScreen', () => {
  it('keeps only who the screen is, and drops every other answer', () => {
    stubApi({
      'GET /session': () => awayWall,
      'GET /notices': () => ({ notices: [] }),
    });
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    client.setQueryData(qk.session.all(), awayWall);
    client.setQueryData(['money', 'budget', {}], { left: 120 });
    client.getMutationCache().build(client, { mutationKey: ['money', 'spend'] });
    renderUi(<AwayScreen />, { client });
    expect(client.getQueryData(['money', 'budget', {}])).toBeUndefined();
    expect(client.getQueryData(qk.session.all())).toEqual(awayWall);
    expect(client.getMutationCache().getAll()).toHaveLength(0);
  });

  it('shows an urgent notice and takes it down with Got it', async () => {
    let notices = [urgent(7, 'Water leak in the basement')];
    const cleared: number[] = [];
    stubApi({
      'GET /session': () => awayWall,
      'GET /notices': () => ({ notices }),
      'DELETE /notices/{id}': ({ path }) => {
        cleared.push(Number(path['id']));
        notices = [];
        return new Response(null, { status: 204 });
      },
    });
    renderUi(<AwayScreen />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Water leak in the basement');
    await userEvent.click(
      screen.getByRole('button', { name: 'Got it: Water leak in the basement' }),
    );
    expect(cleared).toEqual([7]);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('takes an urgent notice down on a locked wall with a parent PIN', async () => {
    const sent: (string | null)[] = [];
    let notices = [urgent(7, 'Water leak in the basement')];
    stubApi({
      'GET /session': () => ({ ...awayWall, isLocked: true }),
      'GET /notices': () => ({ notices }),
      'DELETE /notices/{id}': ({ headers }) => {
        sent.push(headers.get('X-Parent-Pin'));
        if (!headers.has('X-Parent-Pin'))
          return refuse(423, "This screen is locked. It needs a parent's PIN.");
        notices = [];
        return new Response(null, { status: 204 });
      },
      'POST /session/pin': () => {
        sent.push('signed in');
        return awayWall;
      },
    });
    renderUi(<AwayScreen />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Got it: Water leak in the basement' }),
    );
    await tapPin('1234');
    await expect.poll(() => sent).toEqual([null, '1234']);
    await waitFor(() => {
      expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });
  });

  it('never shows a notice fetched before away', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    client.setQueryData(qk.notices.all(), { notices: [urgent(3, 'Fetched before away')] });
    stubApi({
      'GET /session': () => awayWall,
      'GET /notices': () => ({ notices: [urgent(7, 'Water leak in the basement')] }),
    });
    renderUi(<AwayScreen />, { client });
    expect(await screen.findByRole('alert')).toHaveTextContent('Water leak in the basement');
    expect(screen.queryByText('Fetched before away')).not.toBeInTheDocument();
  });

  it('asks a parent for the PIN on a touch and sends it with the write', async () => {
    const sent: (string | null)[] = [];
    stubApi({
      'GET /session': () => awayWall,
      'GET /notices': () => ({ notices: [] }),
      'PUT /away': ({ headers, body }) => {
        sent.push(headers.get('X-Parent-Pin'));
        return headers.has('X-Parent-Pin')
          ? away({ away: body.away })
          : refuse(403, 'This needs a parent.', { type: 'parent_needed' });
      },
    });
    renderUi(<AwayScreen />);
    expect(screen.getByText("Away. A parent's PIN opens the wall")).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Open the wall' }));
    // The clock is the page here, so the pad is drawn above it.
    const clock = screen.getByRole('region', { name: 'Idle wall' });
    expect(Number(getComputedStyle(clock).zIndex)).toBe(0);
    await tapPin('1234');
    await expect.poll(() => sent).toEqual([null, '1234']);
  });

  it("refuses a kid's PIN with the server's sentence and stays away", async () => {
    stubApi({
      'GET /session': () => awayWall,
      'GET /notices': () => ({ notices: [] }),
      // Only a kid's PIN is typed here, so any PIN is refused.
      'PUT /away': ({ headers }) =>
        headers.has('X-Parent-Pin')
          ? refuse(403, "That is not a parent's PIN.")
          : refuse(403, 'This needs a parent.', { type: 'parent_needed' }),
    });
    renderUi(<AwayScreen />);
    await userEvent.click(screen.getByRole('button', { name: 'Open the wall' }));
    await tapPin('2580');
    expect(await screen.findByText("That is not a parent's PIN.")).toBeVisible();
    expect(screen.getByRole('region', { name: 'Idle wall' })).toBeVisible();
  });
});

describe('AwayButton', () => {
  it.each([
    { who: 'a wall', here: session({ deviceKind: 'wall' }), isShown: true },
    {
      who: 'a parent on a phone',
      here: session({ kind: 'sso', deviceKind: 'browser', role: 'parent' }),
      isShown: true,
    },
    {
      who: 'a kid on a phone',
      here: session({ kind: 'sso', deviceKind: 'browser', role: 'kid' }),
      isShown: false,
    },
  ])('is there for $who: $isShown', async ({ here, isShown }) => {
    stubApi({ 'GET /session': () => here });
    renderUi(
      <>
        <AwayButton />
        <span>ready</span>
      </>,
    );
    await screen.findByText('ready');
    if (isShown) expect(await screen.findByRole('button', { name: 'Away' })).toBeVisible();
    else expect(screen.queryByRole('button', { name: 'Away' })).not.toBeInTheDocument();
  });

  it('turns away on once confirmed', async () => {
    const said: boolean[] = [];
    stubApi({
      'GET /session': () => session({ deviceKind: 'wall' }),
      'PUT /away': ({ body }) => {
        said.push(body.away);
        return away({ away: body.away });
      },
    });
    renderUi(<AwayButton />);
    await userEvent.click(await screen.findByRole('button', { name: 'Away' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Turn on away' }));
    await expect.poll(() => said).toEqual([true]);
  });
});

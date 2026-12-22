// eslint-disable-next-line no-restricted-imports -- the test's stand-in for a module's list hook (named hooks are the modules' own)
import { useQuery } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { api } from '@/lib/api';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { goalEntryList, session } from '@/test/wireFixtures';
import { MoreForParentsLine } from './MoreForParentsLine';

const words = 'More for parents · PIN';

// A list the way a module draws it: the flag its answer carried goes to the line.
function List() {
  const list = useQuery({
    queryKey: ['more-for-parents-test'],
    queryFn: () => api('GET /goal-entries'),
  });
  return (
    <>
      <p>{list.isSuccess ? 'The list' : 'Loading'}</p>
      <MoreForParentsLine isMore={list.data?.isMoreForParents === true} />
    </>
  );
}

async function tap(gate: HTMLElement, pin: string) {
  for (const digit of pin) {
    await userEvent.click(within(gate).getByRole('button', { name: digit }));
  }
}

describe('MoreForParentsLine', () => {
  it('is absent for a parent', async () => {
    // The server sends the flag false to a parent; the part reads no role.
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
      'GET /goal-entries': () => goalEntryList({ isMoreForParents: false }),
    });
    renderUi(<List />);
    expect(await screen.findByText('The list')).toBeVisible();
    expect(screen.queryByRole('button', { name: words })).not.toBeInTheDocument();
  });

  it('is absent when nothing was left out', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'device', canAdmin: false }),
      'GET /goal-entries': () => goalEntryList({ isMoreForParents: false }),
    });
    renderUi(<List />);
    expect(await screen.findByText('The list')).toBeVisible();
    expect(screen.queryByRole('button', { name: words })).not.toBeInTheDocument();
  });

  it("asks for a parent's PIN, and after it the list is read again and the line is gone", async () => {
    let here = session({ kind: 'device', canAdmin: false });
    let reads = 0;
    stubApi({
      'GET /session': () => here,
      'GET /goal-entries': () => {
        reads += 1;
        return goalEntryList({ isMoreForParents: !here.canAdmin });
      },
      'POST /session/pin': ({ body }) => {
        expect(body).toEqual({ pin: '1234', parentOnly: true });
        here = session({
          kind: 'pin',
          canAdmin: true,
          personId: 1,
          role: 'parent',
        });
        return here;
      },
    });
    renderUi(<List />);
    await userEvent.click(await screen.findByRole('button', { name: words }));
    await tap(await screen.findByRole('dialog'), '1234');
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: words })).not.toBeInTheDocument();
    });
    expect(reads).toBe(2);
  });

  it("a wrong PIN leaves the line and shows the server's sentence", async () => {
    stubApi({
      'GET /session': () => session({ kind: 'device', canAdmin: false }),
      'GET /goal-entries': () => goalEntryList({ isMoreForParents: true }),
      'POST /session/pin': () => refuse(401, 'Wrong PIN. 4 tries left.'),
    });
    renderUi(<List />);
    await userEvent.click(await screen.findByRole('button', { name: words }));
    const gate = await screen.findByRole('dialog');
    await tap(gate, '9999');
    expect(await within(gate).findByRole('alert')).toHaveTextContent('Wrong PIN. 4 tries left.');
    expect(screen.getByRole('button', { name: words, hidden: true })).toBeInTheDocument();
  });
});

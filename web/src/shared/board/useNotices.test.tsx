import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Notice } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { notice } from '@/test/wireFixtures';
import { useClearNotice, useNoticeList } from './useNotices';

const bins: Notice = notice({
  id: 1,
  type: 'house.bins',
  module: 'house',
  subject: '',
  kind: 'standing',
  level: 'attention',
  title: 'Bins out',
  detail: '',
  count: 1,
  createdAt: '2026-12-14T16:05:00Z',
});

function Notices() {
  const list = useNoticeList();
  const clear = useClearNotice();
  return (
    <>
      {list.data?.notices.map((each) => (
        <button
          key={each.id}
          type="button"
          onClick={() => {
            clear.mutate(each.id);
          }}
        >
          {each.title}
        </button>
      ))}
      {clear.error ? <p role="alert">{clear.error.message}</p> : null}
    </>
  );
}

// useClearNotice is a useChange with a `meanwhile`: these hold for every one.
describe('a change made with useChange', () => {
  it('reads what its route makes stale again, without naming the keys', async () => {
    let up = [bins];
    let reads = 0;
    stubApi({
      'GET /notices': () => {
        reads += 1;
        return { notices: up };
      },
      'DELETE /notices/{id}': () => {
        up = [];
        return undefined;
      },
    });
    renderUi(<Notices />);
    await userEvent.click(await screen.findByRole('button', { name: 'Bins out' }));
    await waitFor(() => {
      expect(reads).toBe(2);
    });
    expect(screen.queryByRole('button', { name: 'Bins out' })).toBeNull();
  });

  it('puts back what it showed meanwhile when the server refuses', async () => {
    stubApi({
      'GET /notices': () => ({ notices: [bins] }),
      'DELETE /notices/{id}': () => refuse(409, 'That one stays up.'),
    });
    renderUi(<Notices />);
    await userEvent.click(await screen.findByRole('button', { name: 'Bins out' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('That one stays up.');
    expect(screen.getByRole('button', { name: 'Bins out' })).toBeVisible();
  });
});

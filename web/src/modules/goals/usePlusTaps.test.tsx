import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { Button } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { goalEntry, personList } from '@/test/wireFixtures';
import { setLastLogged, useLastLogged } from './lastLogged';
import { usePlusTaps } from './usePlusTaps';

const user = userEvent.setup({ delay: null });

function Taps() {
  const taps = usePlusTaps();
  const last = useLastLogged(4, 41);
  return (
    <>
      {taps.map((tap) => (
        <Button key={tap.id} kind="quiet" onClick={tap.onPick}>
          {tap.label}
        </Button>
      ))}
      <p>{last === undefined ? 'Nothing logged' : `Logged ${String(last)}`}</p>
    </>
  );
}

describe("the goals under the dock's +", () => {
  beforeEach(() => {
    setLastLogged(4, 41, undefined);
  });

  it.each([
    {
      name: 'the words on the button, or the title',
      items: [
        { goalId: 4, trackId: 41, title: 'Water', logLabel: 'Drank water', valueMilli: 1000 },
        { goalId: 5, trackId: 51, title: 'Read', valueMilli: 1000 },
      ],
      shown: ['Drank water', 'Read'],
    },
    {
      name: 'whose, when a goal has several numbers',
      items: [
        { goalId: 4, trackId: 41, title: 'Read', valueMilli: 1000, personId: 3 },
        { goalId: 4, trackId: 42, title: 'Read', valueMilli: 1000, personId: 4 },
      ],
      shown: ['Read, Fi', 'Read, Wren'],
    },
  ])('names $name', async ({ items, shown }) => {
    stubApi({ 'GET /people': () => personList(), 'GET /goals/plus': () => ({ items }) });
    renderUi(<Taps />);
    for (const name of shown) expect(await screen.findByRole('button', { name })).toBeVisible();
  });

  it('logs one for today in one tap and keeps the entry for Undo', async () => {
    const logged: unknown[] = [];
    stubApi({
      'GET /goals/plus': () => ({
        items: [{ goalId: 4, trackId: 41, title: 'Water', valueMilli: 1000 }],
      }),
      'POST /goals/{id}/entries': ({ path, body }) => {
        logged.push([path['id'], body]);
        return goalEntry({ id: 88 });
      },
    });
    renderUi(<Taps />);
    await user.click(await screen.findByRole('button', { name: 'Water' }));
    await waitFor(() => {
      expect(logged).toEqual([['4', { trackId: 41, valueMilli: 1000 }]]);
    });
    expect(await screen.findByText('Logged 88')).toBeVisible();
  });

  it('offers nothing to a wall', async () => {
    stubApi({ 'GET /goals/plus': () => ({ items: [] }) });
    renderUi(<Taps />);
    expect(await screen.findByText('Nothing logged')).toBeVisible();
    expect(screen.queryByRole('button')).toBeNull();
  });
});

import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Text } from '../base/Text';
import { Tile } from '../layout/Tile';
import { TileFrameContext } from '../layout/tileFrame';
import { FitList } from './FitList';

/*
jsdom has no layout. The list's box is `room` tall; its nth child is a row 40
tall sitting under the ones before it, and the "+N more" line is 24 tall.
*/
const row = 40;
const line = 24;

function layout(room: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(room);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    const height = this.dataset['more'] === undefined ? row : line;
    return { top: 0, bottom: place < 0 ? room : place * row + height, height } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const lists = {
  rewards: ['Pick the movie', 'Stay up late', 'A day out', 'Spin the wheel'],
  grabs: ['Wash the car', 'Clear the gutters', 'Sweep the path'],
  jobs: ['Feed the dogs', 'Set the table', 'Sort the shoes', 'Tidy the toy bins', 'Bins'],
} as const;

// A tile made short on purpose: room for two rows and the line, then for no row at all.
const cases = Object.entries(lists).flatMap(([list, items]) => [
  { list, items, room: 2 * row + line, shown: items.slice(0, 2), more: items.length - 2 },
  { list, items, room: line, shown: [], more: items.length },
  { list, items, room: 400, shown: items, more: 0 },
]);

describe('a list in a tile shows whole rows and says how many it left out', () => {
  it.each(cases)(
    '$list in $room shows $shown.length rows and +$more',
    ({ items, room, shown, more }) => {
      layout(room);
      renderUi(
        <FitList label="The list" items={items} keyOf={(item) => item}>
          {(item) => <Text>{item}</Text>}
        </FitList>,
      );
      const list = screen.getByRole('list', { name: 'The list' });
      expect(
        within(list)
          .queryAllByRole('listitem')
          .map((item) => item.textContent),
      ).toEqual(shown);
      if (more > 0) expect(within(list).getByText(`+${String(more)} more`)).toBeVisible();
      else expect(within(list).queryByText(/more$/)).toBeNull();
    },
  );

  it('opens what holds every row from "+N more"', async () => {
    layout(row + line);
    const onMore = vi.fn();
    renderUi(
      <FitList label="The list" items={lists.grabs} keyOf={(item) => item} onMore={onMore}>
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    await userEvent.click(screen.getByRole('button', { name: '+2 more' }));
    expect(onMore).toHaveBeenCalledOnce();
  });
});

describe('a tile on a board fades out at its foot when what is in it is taller', () => {
  it.each([
    { name: 'taller than its box', content: 900, box: 300, isOver: true },
    { name: 'fits its box', content: 200, box: 300, isOver: false },
  ])('$name: fade $isOver', ({ content, box, isOver }) => {
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(content);
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
    renderUi(
      <TileFrameContext value={{ size: '2x1' }}>
        <Tile label="Rewards">
          <Text>Pick the movie</Text>
        </Tile>
      </TileFrameContext>,
    );
    const body = screen.getByText('Pick the movie').closest('[data-over]');
    if (isOver) expect(body).not.toBeNull();
    else expect(body).toBeNull();
  });
});

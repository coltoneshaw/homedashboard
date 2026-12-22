import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import type { ComponentProps } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { samplePeople } from '../fixtures/peopleFixtures';
import { ScrollList } from './ScrollList';
import { TileFrameContext } from './tileFrame';
import type { TileFrame } from './tileFrame';

const [first, second, third, fourth] = samplePeople;
const family = [
  { name: 'Alex', color: first.color },
  { name: 'Jo', color: second.color },
  { name: 'Finn', color: third.color },
  { name: 'Wren', color: fourth.color },
] as const;

const headings = ['Kitchen', 'Garden', 'Garage', 'Bedrooms', 'Outside'] as const;

type Groups = ComponentProps<typeof ScrollList>['groups'];

/**
Forty rows of a made-up thing under five headings, eight to a heading, each
with a face and a button that names its row.
*/
function fortyRows({ withControls = false } = {}): Groups {
  return headings.map((heading, group) => ({
    heading,
    rows: Array.from({ length: 8 }, (_, index) => {
      const name = `Thing ${String(group * 8 + index + 1)}`;
      return {
        id: name,
        name,
        people: [family[index % family.length] ?? family[0]],
        words: 'Due Friday',
        ...(index === 0 && { badge: { tone: 'attention' as const, label: 'Late' } }),
        ...(withControls && { control: <Button kind="soft">{`Open ${name}`}</Button> }),
      };
    }),
  }));
}

/**
A list whose reset key is who is here, and a button that changes who that is.
*/
function WhoeverIsHere() {
  const [here, setHere] = useState('alex');
  return (
    <>
      <Button
        onClick={() => {
          setHere('finn');
        }}
      >
        Finn is here
      </Button>
      <ScrollList label="Everything in here" count={40} resetKey={here} groups={fortyRows()} />
    </>
  );
}

const arranging: TileFrame = {
  size: '2x3',
  arranging: {
    drag: { 'data-placement': 'design.thing', 'data-arranging': true },
    controls: () => null,
    corner: () => null,
  },
};

describe('ScrollList', () => {
  it('draws every row under its heading', () => {
    renderUi(<ScrollList label="Everything in here" count={40} groups={fortyRows()} />);
    expect(screen.getAllByRole('listitem')).toHaveLength(40);
    for (const heading of headings) {
      expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument();
    }
    const kitchen = screen.getAllByRole('list')[0];
    if (!kitchen) throw new Error('no list drawn');
    expect(within(kitchen).getByText('Thing 1')).toBeInTheDocument();
    expect(within(kitchen).getByText('Late')).toBeInTheDocument();
    expect(within(kitchen).getAllByText('Due Friday')).toHaveLength(8);
    expect(screen.getAllByRole('img', { name: 'Alex' })).toHaveLength(10);
  });

  it('does not draw a heading with no rows under it', () => {
    renderUi(
      <ScrollList
        label="Everything in here"
        count={1}
        groups={[
          { heading: 'Kitchen', rows: [{ id: 'a', name: 'Thing 1' }] },
          { heading: 'Garden', rows: [] },
        ]}
      />,
    );
    expect(screen.getByRole('heading', { name: 'Kitchen' })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Garden' })).not.toBeInTheDocument();
  });

  it('names the region and says how many rows it holds', () => {
    renderUi(<ScrollList label="Everything in here" count={40} groups={fortyRows()} />);
    const region = screen.getByRole('region', { name: 'Everything in here' });
    expect(region).toHaveAccessibleDescription('40 in all');
    expect(screen.getByText('40')).toBeVisible();
  });

  it('makes a heading a link when it is given one', () => {
    renderUi(
      <ScrollList
        label="Everything in here"
        count={2}
        groups={[
          { heading: 'Kitchen', href: '/kitchen', rows: [{ id: 'a', name: 'Thing 1' }] },
          { heading: 'Garden', rows: [{ id: 'b', name: 'Thing 2' }] },
        ]}
      />,
    );
    expect(screen.getByRole('link', { name: 'Kitchen' })).toHaveAttribute('href', '/kitchen');
    expect(screen.getByRole('heading', { name: 'Garden' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Garden' })).not.toBeInTheDocument();
  });

  it('reaches every control by keyboard', async () => {
    const user = userEvent.setup();
    renderUi(
      <ScrollList
        label="Everything in here"
        count={40}
        groups={fortyRows({ withControls: true })}
      />,
    );
    await user.tab();
    expect(screen.getByRole('region', { name: 'Everything in here' })).toHaveFocus();
    for (let index = 1; index <= 40; index += 1) {
      await user.tab();
      expect(screen.getByRole('button', { name: `Open Thing ${String(index)}` })).toHaveFocus();
    }
  });

  it('returns to the top when its reset key changes', async () => {
    renderUi(<WhoeverIsHere />);
    const before = screen.getByRole('region', { name: 'Everything in here' });
    before.scrollTop = 400;
    expect(before.scrollTop).toBe(400);
    await userEvent.click(screen.getByRole('button', { name: 'Finn is here' }));
    expect(screen.getByRole('region', { name: 'Everything in here' }).scrollTop).toBe(0);
  });

  it('is inert while its tile is being arranged', () => {
    renderUi(
      <>
        <ScrollList label="Being read" count={40} groups={fortyRows()} />
        <TileFrameContext value={arranging}>
          <ScrollList label="Being arranged" count={40} groups={fortyRows()} />
        </TileFrameContext>
      </>,
    );
    expect(screen.getByRole('region', { name: 'Being read' }).closest('[inert]')).toBeNull();
    expect(
      screen.getByRole('region', { name: 'Being arranged' }).closest('[inert]'),
    ).not.toBeNull();
  });
});

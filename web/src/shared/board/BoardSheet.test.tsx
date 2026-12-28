import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import type { BoardItem } from '@/lib/wire';
import { BoardSheet } from '@/shared/board';
import { Button, Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { resetBoards } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import type { Placement } from './widget';
import { WidgetTile } from './WidgetTile';

const nameOf = (raw: unknown): string => {
  if (typeof raw === 'string') return raw;
  if (typeof raw === 'object' && raw !== null && 'name' in raw && typeof raw.name === 'string') {
    return raw.name;
  }
  return 'nobody';
};

const clock = defineWidget({
  id: 'design.clock',
  name: 'The clock',
  sizes: ['1x1'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Clock">
      <Text>The clock</Text>
    </WidgetTile>
  ),
});

const pet = defineWidget({
  id: 'design.pet',
  name: 'A pet',
  sizes: ['1x1'],
  parse: (raw) => ({ name: nameOf(raw) }),
  useChoices: () =>
    ['Rex', 'Tom'].map((name) => ({ id: `design.pet:${name}`, label: name, settings: name })),
  Settings: ({ settings, onChange }) => (
    <Button
      onClick={() => {
        onChange({ name: 'Max' });
      }}
    >{`Call ${settings.name} Max`}</Button>
  ),
  Component: ({ settings }) => (
    <WidgetTile label={settings.name}>
      <Text>{`Feed ${settings.name}`}</Text>
    </WidgetTile>
  ),
});

const design = defineModule({ id: 'design', name: 'Design', widgets: [clock, pet] });

const rex: Placement = { id: 'design.pet:Rex', widget: 'design.pet', size: '1x1', settings: 'Rex' };
const kept: Placement = { id: 'design.clock', widget: 'design.clock', size: '1x1' };

/**
The server for one board, "design.thing.1": how many times it was asked for
it, and every arrangement it was sent, which it answers with after.
*/
function serve({ canArrange = true }: { canArrange?: boolean } = {}) {
  const asked = { gets: 0, puts: [] as BoardItem[][] };
  let board = {
    key: 'design.thing.1',
    isArranged: false,
    canArrange,
    isLocked: false,
    items: [] as BoardItem[],
  };
  stubApi({
    'GET /boards/{key}': () => {
      asked.gets += 1;
      return board;
    },
    'PUT /boards/{key}': ({ body }) => {
      asked.puts.push(body.items);
      board = { ...board, isArranged: true, items: body.items };
      return board;
    },
  });
  return asked;
}

/**
A screen with a button that opens the sheet, and a line that says whether
it is open, as `SheetHost` keeps a sheet mounted while it is closed.
*/
function Host({ isOpenAtFirst = true, keeps }: { isOpenAtFirst?: boolean; keeps?: Placement[] }) {
  const [isOpen, setIsOpen] = useState(isOpenAtFirst);
  return (
    <RegistryProvider modules={[design]}>
      <Button
        onClick={() => {
          setIsOpen(true);
        }}
      >
        Open the thing
      </Button>
      <Text>{isOpen ? 'The sheet is open' : 'The sheet is closed'}</Text>
      <BoardSheet
        isOpen={isOpen}
        onClose={() => {
          setIsOpen(false);
        }}
        title="The thing"
        board="design.thing.1"
        subject={{ kind: 'design.thing', id: '1' }}
        defaults={[rex]}
        {...(keeps && { keeps })}
      />
    </RegistryProvider>
  );
}

const sheet = () => screen.getByRole('dialog', { name: 'The thing' });

const stillOpen = () => {
  expect(screen.getByText('The sheet is open')).toBeInTheDocument();
  expect(sheet()).toBeVisible();
};

const arrange = async () => {
  await userEvent.click(await within(sheet()).findByRole('button', { name: 'Arrange' }));
};

describe('BoardSheet', () => {
  it('draws its starting tiles', async () => {
    serve();
    renderUi(<Host />);
    const opened = await screen.findByRole('dialog', { name: 'The thing' });
    expect(within(opened).getByRole('heading', { level: 1, name: 'The thing' })).toBeVisible();
    expect(await within(opened).findByText('Feed Rex')).toBeVisible();
  });

  it('asks for nothing while it is closed', async () => {
    const asked = serve();
    renderUi(<Host isOpenAtFirst={false} />);
    expect(screen.getByText('The sheet is closed')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(asked.gets).toBe(0);
    await userEvent.click(screen.getByRole('button', { name: 'Open the thing' }));
    expect(await within(sheet()).findByText('Feed Rex')).toBeVisible();
    await waitFor(() => {
      expect(asked.gets).toBe(1);
    });
  });

  it('lets someone who may arrange do it inside the sheet', async () => {
    const asked = serve();
    const first = renderUi(<Host keeps={[kept]} />);
    await arrange();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Rex' }));
    await userEvent.keyboard('{ArrowLeft}');
    await waitFor(() => {
      expect(asked.puts.map((items) => items.map(({ id }) => id))).toEqual([
        ['design.pet:Rex', 'design.clock'],
      ]);
    });
    stillOpen();
    first.unmount();

    resetBoards();
    serve({ canArrange: false });
    renderUi(<Host />);
    expect(await within(sheet()).findByText('Feed Rex')).toBeVisible();
    await waitFor(() => {
      expect(within(sheet()).queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
  });

  it('adds from the gallery inside the sheet', async () => {
    const asked = serve();
    renderUi(<Host />);
    await arrange();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    await userEvent.click(within(gallery).getByRole('button', { name: 'Put Tom on this page' }));
    expect(await within(sheet()).findByText('Feed Tom')).toBeVisible();
    await waitFor(() => {
      expect(asked.puts).toHaveLength(1);
    });
    stillOpen();
  });

  it("keeps a picked tile's controls on the tile, not in the corner bar", async () => {
    serve();
    renderUi(<Host />);
    await arrange();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Rex' }));
    const takeOff = await within(sheet()).findByRole('button', { name: 'Take Rex off this page' });
    expect(
      within(screen.getByRole('toolbar', { name: 'Arranging' })).queryByRole('button', {
        name: 'Take Rex off this page',
      }),
    ).not.toBeInTheDocument();
    expect(takeOff.closest('[data-placement]')).not.toBeNull();
  });

  it('sets a tile inside the sheet', async () => {
    const asked = serve();
    renderUi(<Host />);
    await arrange();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Rex' }));
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Settings for Rex' }));
    const editor = await screen.findByRole('dialog', { name: 'Set up a tile: A pet' });
    await userEvent.click(within(editor).getByRole('button', { name: 'Call Rex Max' }));
    expect(await within(sheet()).findByText('Feed Max')).toBeVisible();
    await waitFor(() => {
      expect(asked.puts).toEqual([[{ ...rex, settings: { name: 'Max' } }]]);
    });
    stillOpen();
  });

  it('closes only the dialog over it on Escape, and takes focus back', async () => {
    serve();
    renderUi(<Host />);
    await arrange();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    await waitFor(() => {
      expect(gallery).toContainElement(document.activeElement as HTMLElement | null);
    });
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add a tile' })).not.toBeInTheDocument();
    });
    stillOpen();
    await waitFor(() => {
      expect(sheet()).toContainElement(document.activeElement as HTMLElement | null);
    });
    // With nothing over it, Escape closes the sheet itself.
    await userEvent.keyboard('{Escape}');
    expect(await screen.findByText('The sheet is closed')).toBeInTheDocument();
  });

  it('leaves arranging when it closes', async () => {
    serve();
    renderUi(<Host />);
    await arrange();
    expect(within(sheet()).getByRole('button', { name: 'Done' })).toBeVisible();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Close' }));
    expect(await screen.findByText('The sheet is closed')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Open the thing' }));
    expect(await within(sheet()).findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(within(sheet()).queryByRole('button', { name: 'Rex' })).not.toBeInTheDocument();
    expect(within(sheet()).queryByRole('button', { name: 'Add a tile' })).not.toBeInTheDocument();
  });

  it('offers no way to remove a kept tile', async () => {
    serve();
    renderUi(<Host keeps={[kept]} />);
    await arrange();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Clock' }));
    expect(
      within(sheet()).queryByRole('button', { name: 'Take Clock off this page' }),
    ).not.toBeInTheDocument();
    await userEvent.click(within(sheet()).getByRole('button', { name: 'Rex' }));
    expect(within(sheet()).getByRole('button', { name: 'Take Rex off this page' })).toBeVisible();
  });
});

import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import { board, boardItem, moduleEntry, moduleList } from '@/test/wireFixtures';
import type { Module as Said } from '@/lib/wire';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { resetBoards, useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { defineWidget, noSettings } from './widget';
import { WidgetTile } from './WidgetTile';

/**
A made-up widget of the sample module that needs Money on.
*/
function needsMoney(id: string, name: string) {
  return defineWidget({
    id,
    name,
    sizes: ['1x1'],
    needsModules: ['money'],
    parse: noSettings,
    Component: () => (
      <WidgetTile label={name}>
        <Text>{`${name} here`}</Text>
      </WidgetTile>
    ),
  });
}

const plain = (name: string) =>
  defineWidget({
    id: `sample.${name.toLowerCase()}`,
    name,
    sizes: ['1x1'],
    parse: noSettings,
    Component: () => (
      <WidgetTile label={name}>
        <Text>{`${name} here`}</Text>
      </WidgetTile>
    ),
  });

const sample = defineModule({
  id: 'sample',
  name: 'Sample',
  widgets: [
    plain('First'),
    needsMoney('sample.saved', 'Saved'),
    plain('Last'),
    needsMoney('sample.spent', 'Spent'),
  ],
});

const money = defineModule({
  id: 'money',
  name: 'Money',
  routes: [{ path: '/money', Component: () => null }],
});

function SampleBoard() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('sample', { defaults: [] });
  return (
    <>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </>
  );
}

/**
The server: a board with Saved placed between First and Last, and Money
on or off, with its page sent to this reader or kept from them.
*/
function server(isMoneyOn: boolean, moneyPages: readonly string[]) {
  const puts: unknown[] = [];
  const said: Said = moduleEntry({
    id: 'money',
    name: 'Money',
    about: '',
    isEnabled: isMoneyOn,
    isCore: false,
    pages: [...moneyPages],
  });
  stubApi({
    'GET /modules': () =>
      moduleList({
        modules: [said],
        widgets: (sample.widgets ?? []).map((widget) => widget.id),
      }),
    'GET /boards/{key}': () =>
      board({
        key: 'sample',
        isArranged: true,
        canArrange: true,
        isLocked: false,
        items: [
          boardItem({ id: 'sample.first', widget: 'sample.first', size: '1x1' }),
          boardItem({ id: 'sample.saved', widget: 'sample.saved', size: '1x1' }),
          boardItem({ id: 'sample.last', widget: 'sample.last', size: '1x1' }),
        ],
      }),
    'PUT /boards/{key}': () => {
      puts.push('put');
      return new Response(null, { status: 500 });
    },
  });
  return puts;
}

const tiles = () => screen.getAllByText(/ here$/).map((each) => each.textContent);

/**
Draws the board and waits until it shows these tiles, as the server's
answer about the modules has it; then opens the gallery.
*/
async function drawAndOpenGallery(expected: readonly string[]) {
  const drawn = renderUi(<SampleBoard />, { modules: [sample, money] });
  await waitFor(() => {
    expect(tiles()).toEqual(expected);
  });
  await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
  await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
  await screen.findByRole('dialog', { name: 'Add a widget' });
  return drawn;
}

describe('a widget that needs another module on', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('skips a placed tile while a needed module is off, and puts it back', async () => {
    const off = server(false, ['/money']);
    const first = await drawAndOpenGallery(['First here', 'Last here']);
    expect(screen.queryByRole('button', { name: 'Put Spent on this page' })).toBeNull();
    first.unmount();
    resetBoards();

    const on = server(true, ['/money']);
    const second = await drawAndOpenGallery(['First here', 'Saved here', 'Last here']);
    expect(screen.getByRole('button', { name: 'Put Spent on this page' })).toBeVisible();
    second.unmount();
    resetBoards();

    // Money is on but its page is kept from this reader: the switch is what counts.
    const kept = server(true, []);
    await drawAndOpenGallery(['First here', 'Saved here', 'Last here']);
    expect(screen.getByRole('button', { name: 'Put Spent on this page' })).toBeVisible();

    expect([...off, ...on, ...kept]).toEqual([]);
  });
});

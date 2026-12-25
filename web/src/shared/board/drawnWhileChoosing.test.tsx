import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { board } from '@/test/wireFixtures';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import type { Placement } from './widget';
import { WidgetTile } from './WidgetTile';

// A widget named by what the server lists, with nothing listed yet (the family is on its way).
function widgetFor(isDrawnWhileChoosing: boolean, listed: readonly string[]) {
  return defineWidget({
    id: 'test.card',
    name: 'A card',
    sizes: ['1x1'],
    parse: noSettings,
    useChoices: () => listed.map((id) => ({ id, label: id })),
    ...(isDrawnWhileChoosing && { isDrawnWhileChoosing }),
    Component: () => (
      <WidgetTile label="Card">
        <Text>Card drawn</Text>
      </WidgetTile>
    ),
  });
}

const tiles: readonly Placement[] = [{ id: 'test.card:1', widget: 'test.card', size: '1x1' }];

function Wall({
  isDrawnWhileChoosing,
  listed,
}: {
  isDrawnWhileChoosing: boolean;
  listed: string[];
}) {
  const layout = useBoardLayout('test', { defaults: tiles });
  const module = defineModule({
    id: 'test',
    name: 'Test',
    widgets: [widgetFor(isDrawnWhileChoosing, listed)],
  });
  return (
    <RegistryProvider modules={[module]}>
      <Board layout={layout} />
    </RegistryProvider>
  );
}

beforeEach(() => {
  stubApi({ 'GET /boards/{key}': () => board({ key: 'test' }) });
});

describe('a tile named by what the server lists', () => {
  it.each([
    {
      what: 'nothing listed yet, and it says it is drawn meanwhile',
      flag: true,
      listed: [],
      drawn: true,
    },
    { what: 'nothing listed yet, and it does not', flag: false, listed: [], drawn: false },
    { what: 'others listed, but not its own', flag: true, listed: ['test.card:2'], drawn: false },
    { what: 'its own listed', flag: true, listed: ['test.card:1'], drawn: true },
  ])('with $what', async ({ flag, listed, drawn }) => {
    renderUi(<Wall isDrawnWhileChoosing={flag} listed={listed} />);
    if (drawn) expect(await screen.findByText('Card drawn')).toBeVisible();
    else {
      await new Promise((done) => {
        setTimeout(done, 100);
      });
      expect(screen.queryByText('Card drawn')).toBeNull();
    }
  });
});

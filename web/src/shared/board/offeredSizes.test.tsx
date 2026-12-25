import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { board } from '@/test/wireFixtures';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import { WidgetTile } from './WidgetTile';

// A widget that no longer offers the size it was saved at.
const movies = defineWidget({
  id: 'test.movies',
  name: 'Movies',
  sizes: ['2x1', '2x2'],
  parse: noSettings,
  Component: ({ size }) => (
    <WidgetTile label="Movies">
      <Text>{`Movies at ${size}`}</Text>
    </WidgetTile>
  ),
});

function Wall() {
  const layout = useBoardLayout('test', { defaults: [] });
  const [isArranging, setIsArranging] = useState(false);
  const module = defineModule({ id: 'test', name: 'Test', widgets: [movies] });
  return (
    <RegistryProvider modules={[module]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

describe('a saved size its widget no longer offers', () => {
  it('is drawn at the nearest offered size, and what is saved is not rewritten until a parent arranges', async () => {
    const writes: unknown[] = [];
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'test',
          isArranged: true,
          canArrange: true,
          items: [{ id: 'test.movies', widget: 'test.movies', size: '1x1' }],
        }),
      'PUT /boards/{key}': ({ body }) => {
        writes.push(body);
        return board({ key: 'test', isArranged: true, canArrange: true });
      },
    });
    renderUi(<Wall />);
    expect(await screen.findByText('Movies at 2x1')).toBeVisible();
    expect(writes).toEqual([]);
    // Arranging does not write it either; only a change does.
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    expect(await screen.findByText('Movies at 2x1')).toBeVisible();
    expect(writes).toEqual([]);
  });
});

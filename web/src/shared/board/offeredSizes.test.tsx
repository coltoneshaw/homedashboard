import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { Button, Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, boardItem } from '@/test/wireFixtures';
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

const other = defineWidget({
  id: 'test.other',
  name: 'Other',
  sizes: ['1x1'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Other">
      <Text>Other</Text>
    </WidgetTile>
  ),
});

const module = defineModule({ id: 'test', name: 'Test', widgets: [movies, other] });

function Inside() {
  const layout = useBoardLayout('test', { defaults: [] });
  const [isArranging, setIsArranging] = useState(false);
  return (
    <>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Button
        onClick={() => {
          layout.moveBefore('test.other', 'test.movies');
        }}
      >
        Move other
      </Button>
      <Board layout={layout} isArranging={isArranging} />
    </>
  );
}

function Wall() {
  return (
    <RegistryProvider modules={[module]}>
      <Inside />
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
          items: [boardItem({ id: 'test.movies', widget: 'test.movies', size: '1x1' })],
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

  it('saves the snapped size when another tile is moved, never the old one', async () => {
    const writes: { items: { id: string; size: string }[] }[] = [];
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'test',
          isArranged: true,
          canArrange: true,
          items: [
            boardItem({ id: 'test.movies', widget: 'test.movies', size: '1x1' }),
            boardItem({ id: 'test.other', widget: 'test.other', size: '1x1' }),
          ],
        }),
      'PUT /boards/{key}': ({ body }) => {
        writes.push(body);
        return board({ key: 'test', isArranged: true, canArrange: true });
      },
    });
    renderUi(<Wall />);
    expect(await screen.findByText('Movies at 2x1')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Move other' }));
    await waitFor(() => {
      expect(writes).toHaveLength(1);
    });
    expect(writes[0]?.items).toEqual([
      expect.objectContaining({ id: 'test.other', size: '1x1' }),
      expect.objectContaining({ id: 'test.movies', size: '2x1' }),
    ]);
  });
});

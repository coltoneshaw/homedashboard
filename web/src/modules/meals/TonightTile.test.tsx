import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { useState } from 'react';
import { renderModule } from '@/test/renderUi';
import { ArrangeButton, Board, BoardPage, defineModule, useBoardLayout } from '@/shared/board';
import { mealsModule } from './module';

function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      defaults={[{ id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' }]}
    />
  );
}

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

const defaults = [{ id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' }] as const;

/**
The board with its Arrange button, which the shell draws on a real screen.
*/
function Arrangeable() {
  const [isArranging, setArranging] = useState(false);
  const layout = useBoardLayout('arrangehost', { defaults });
  return (
    <>
      <ArrangeButton isArranging={isArranging} onChange={setArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </>
  );
}

const arrangeHost = defineModule({
  id: 'arrangehost',
  name: 'Host',
  routes: [{ path: '/arrange', Component: Arrangeable }],
});

function show() {
  return renderModule(host, { at: '/host', beside: [mealsModule] });
}

describe('Dinner tonight', () => {
  it.each([
    { how: 'the whole tile', name: 'Open the recipe for Chicken fajitas' },
    { how: 'the Recipe button', name: 'Recipe' },
  ])('opens the dinner with its recipe from $how', async ({ name }) => {
    show();
    await userEvent.click(await screen.findByRole('button', { name }));
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(within(sheet).getByText('Start the rice.')).toBeVisible();
  });

  it('is not a target while the board is arranged', async () => {
    renderModule(arrangeHost, { at: '/arrange', beside: [mealsModule] });
    expect(
      await screen.findByRole('button', { name: 'Open the recipe for Chicken fajitas' }),
    ).toBeVisible();
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(await screen.findByRole('button', { name: 'Add a tile' })).toBeVisible();
    expect(
      screen.queryByRole('button', { name: 'Open the recipe for Chicken fajitas' }),
    ).toBeNull();
  });
});

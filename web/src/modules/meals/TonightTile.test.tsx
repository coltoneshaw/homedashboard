import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { BoardPage, defineModule } from '@/shared/board';
import { mealsModule } from './module';

function show() {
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
});

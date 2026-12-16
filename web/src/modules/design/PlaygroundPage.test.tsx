import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { Board, resetBoards, useBoardLayout } from '@/shared/board';
import { renderUi } from '@/test/renderUi';
import { PlaygroundPage } from './PlaygroundPage';

const swimming = {
  id: 'basics.progress:1',
  widget: 'basics.progress',
  size: '1x1',
  settings: { title: 'Swimming lessons', follow: '', done: 6, of: 10, drawing: 'ring' },
} as const;

function ParentsBoard() {
  const layout = useBoardLayout('test.parents', { defaults: [swimming] });
  return <Board layout={layout} isArranging isParentsBoard />;
}

function LinkedOffParentsBoard() {
  const layout = useBoardLayout('test.wall', {
    defaults: [{ ...swimming, settings: { ...swimming.settings, follow: 'c-groceries' } }],
  });
  return <Board layout={layout} />;
}

describe('PlaygroundPage', () => {
  beforeEach(() => {
    resetBoards();
  });

  it('starts with one of each tile a parent fills in', () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    expect(screen.getByRole('heading', { name: 'Widget playground' })).toBeVisible();
    expect(screen.getByText('Press Arrange.')).toBeVisible();
    expect(screen.getByText('until the camping trip')).toBeVisible();
    expect(screen.getByText('read this year')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Swimming lessons: 60 percent' })).toBeVisible();
  });

  it('adds the same widget more than once, each a tile of its own', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    // Each is drawn as it would look, with words a family might write.
    expect(within(gallery).getByText('Gran comes on Sunday.')).toBeVisible();
    await userEvent.click(within(gallery).getByRole('button', { name: 'Put A note on this page' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Put A note on this page' }));
    expect(screen.getAllByRole('button', { name: 'Settings for Note' })).toHaveLength(2);
  });

  it('sets the size of the grid on a picture of it', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(
      screen.getByRole('button', { name: 'Size of the grid: 6 across, 3 down' }),
    );
    const picker = await screen.findByRole('dialog', { name: 'Size of the grid' });
    expect(within(picker).getByRole('button', { name: '6 across, 3 down' })).toBePressed();
    await userEvent.click(within(picker).getByRole('button', { name: '7 across, 4 down' }));
    await userEvent.click(
      await screen.findByRole('button', { name: 'Size of the grid: 7 across, 4 down' }),
    );
    // A board can also be on no grid at all, its rows sharing the screen.
    await userEvent.click(await screen.findByRole('button', { name: 'No grid' }));
    expect(await screen.findByRole('button', { name: 'Size of the grid: none' })).toBeVisible();
  });

  it('changes what a tile says from its settings', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Books' }));
    const panel = await screen.findByRole('dialog');
    const title = within(panel).getByRole('textbox', { name: 'Title' });
    await userEvent.clear(title);
    await userEvent.type(title, 'Films');
    await userEvent.click(within(panel).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('button', { name: 'Settings for Films' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Settings for Books' })).toBeNull();
  });

  it('does not save a setting that is wrong, and says why', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Countdown' }));
    const panel = await screen.findByRole('dialog');
    const day = within(panel).getByRole('textbox', { name: 'The day' });
    await userEvent.clear(day);
    await userEvent.type(day, 'June');
    await userEvent.click(within(panel).getByRole('button', { name: 'Save' }));
    expect(within(panel).getByText('Write the day as 2027-06-14')).toBeVisible();
    expect(screen.getByText('until the camping trip')).toBeVisible();
  });

  it('does not offer a link to what is for the parents alone', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Swimming lessons' }));
    const panel = await screen.findByRole('dialog');
    // Money's numbers are the only ones there are, and this page is not the parents'.
    expect(within(panel).queryByRole('combobox', { name: 'Linked to' })).toBeNull();
    expect(within(panel).getByRole('textbox', { name: /Done so far/ })).toBeVisible();
  });

  it('links a tile to a number another module keeps, on a board for the parents', async () => {
    renderUi(<ParentsBoard />);
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Swimming lessons' }));
    const panel = await screen.findByRole('dialog');
    await userEvent.selectOptions(
      within(panel).getByRole('combobox', { name: 'Linked to' }),
      'Money: Groceries budget',
    );
    // The tile beside the form shows the link before it is kept, and the
    // numbers typed by hand are no longer asked for.
    expect(within(panel).getByText('52% of the limit used')).toBeVisible();
    expect(within(panel).queryByRole('textbox', { name: /Done so far/ })).toBeNull();
    // With no title of its own it is named after what it is linked to.
    await userEvent.clear(within(panel).getByRole('textbox', { name: 'Title' }));
    await userEvent.click(within(panel).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('img', { name: 'Groceries budget: 52 percent' })).toBeVisible();
    // How the budget is going rides on the tile, in the budget's own words.
    expect(screen.getByText(/^(On track|Needs a push|Behind)$/)).toBeVisible();
  });

  it("shows a tile linked to the parents' number as typed in, off their board", () => {
    renderUi(<LinkedOffParentsBoard />);
    expect(screen.getByRole('img', { name: 'Swimming lessons: 60 percent' })).toBeVisible();
    expect(screen.queryByText(/of the limit used/)).toBeNull();
  });

  it('keeps nothing when the tile is left without saving', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Books' }));
    const panel = await screen.findByRole('dialog');
    await userEvent.clear(within(panel).getByRole('textbox', { name: 'Title' }));
    await userEvent.type(within(panel).getByRole('textbox', { name: 'Title' }), 'Films');
    await userEvent.click(within(panel).getByRole('button', { name: 'Cancel' }));
    expect(screen.getByRole('button', { name: 'Settings for Books' })).toBeVisible();
  });
});

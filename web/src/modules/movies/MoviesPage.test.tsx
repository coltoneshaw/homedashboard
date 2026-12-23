import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { moviesModule } from './module';

describe('MoviesPage', () => {
  it('shows the Friday film, both shelves and the queue', () => {
    renderModule(moviesModule, { at: '/movies' });
    expect(screen.getByRole('heading', { name: 'Movies' })).toBeVisible();
    expect(screen.getByText('Family movie night')).toBeVisible();
    expect(screen.getByRole('heading', { level: 2, name: 'The Snowy Owl Express' })).toBeVisible();
    expect(screen.getByText('Ready to watch at home')).toBeVisible();
    expect(screen.getByText('New releases')).toBeVisible();
    expect(screen.getByRole('button', { name: /A Dragon in Apartment 4/ })).toBeVisible();
    expect(screen.getByText('Fi asked · For everyone')).toBeVisible();
    expect(screen.getByText('Wren asked · a parent said yes')).toBeVisible();
  });

  it('filters the films by what is typed in the search box', async () => {
    renderModule(moviesModule, { at: '/movies' });
    await userEvent.type(screen.getByRole('textbox', { name: 'Search for a film' }), 'robot');
    expect(screen.getByRole('button', { name: /Robot in the Rhubarb/ })).toBeVisible();
    expect(screen.queryByRole('button', { name: /A Dragon in Apartment 4/ })).toBeNull();
    expect(screen.getByText('Nothing here called "robot".')).toBeVisible();
  });

  it('changes the film for Friday from what is ready at home', async () => {
    renderModule(moviesModule, { at: '/movies' });
    await userEvent.click(screen.getByRole('button', { name: 'Change the film' }));
    const dialog = await screen.findByRole('dialog', { name: 'Pick a film for Friday' });
    expect(within(dialog).queryByRole('button', { name: /The Quiet Harbor/ })).toBeNull();
    await userEvent.click(within(dialog).getByRole('button', { name: /The Lighthouse Mice/ }));
    expect(screen.getByRole('heading', { level: 2, name: 'The Lighthouse Mice' })).toBeVisible();
  });

  it('opens a film, asks for it and puts it in the queue with who asked', async () => {
    renderModule(moviesModule, { at: '/movies' });
    await userEvent.click(screen.getByRole('button', { name: /A Dragon in Apartment 4/ }));
    const sheet = await screen.findByRole('dialog', { name: /A Dragon in Apartment 4/ });
    expect(within(sheet).getByText('1 hr 33 min')).toBeVisible();
    expect(within(sheet).getByText(/He is also a dragon/)).toBeVisible();
    await userEvent.click(within(sheet).getByRole('button', { name: 'Ask for it' }));
    const who = await screen.findByRole('dialog', { name: 'Who is asking?' });
    await userEvent.click(within(who).getByRole('button', { name: /Wren/ }));
    const row = screen.getByRole('group', { name: 'A Dragon in Apartment 4' });
    expect(within(row).getByText('Wren asked · For everyone')).toBeVisible();
  });

  it('lets a parent say yes, which moves the film to on its way', async () => {
    renderModule(moviesModule, { at: '/movies' });
    const row = screen.getByRole('group', { name: 'Otters in Orbit' });
    await userEvent.click(within(row).getByRole('button', { name: 'Yes' }));
    expect(screen.getByText('Fi asked · a parent said yes')).toBeVisible();
    expect(screen.getByText('Nobody is waiting.')).toBeVisible();
  });

  it('lets a parent say not this one, which takes it out of the queue', async () => {
    renderModule(moviesModule, { at: '/movies' });
    const row = screen.getByRole('group', { name: 'Otters in Orbit' });
    await userEvent.click(within(row).getByRole('button', { name: 'Not this one' }));
    expect(screen.getByText('Nobody is waiting.')).toBeVisible();
    expect(screen.getByRole('button', { name: /Not this one.*Otters in Orbit/ })).toBeVisible();
  });
});

/*
jsdom has no layout, so this draws one: a list is `room` tall, a poster 40
tall, one under another, and the "+N more" line 24 with an 8 gap.
*/
function layout(room: number) {
  const rowsRoom = (rows: Element) =>
    Math.max(0, room - (rows.nextElementSibling?.hasAttribute('data-more') ? 32 : 0));
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.getAttribute('role') === 'list' ? rowsRoom(this) : room;
  });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const parent = this.parentElement;
    if (parent && this.dataset['more'] !== undefined) {
      const rows = this.previousElementSibling;
      const top = rows ? rowsRoom(rows) + 8 : 0;
      return { top, bottom: top + 24, height: 24 } as DOMRect;
    }
    if (parent && this.getAttribute('role') === 'listitem') {
      const place = [...parent.children].indexOf(this);
      return { top: place * 40, bottom: place * 40 + 40, height: 40 } as DOMRect;
    }
    const height = this.getAttribute('role') === 'list' ? rowsRoom(this) : room;
    return { top: 0, bottom: height, height } as DOMRect;
  });
}

describe('the shelves in a short tile', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([
    { shelf: 'Ready to watch at home', kept: 2, line: '+4 more', room: 2 * 40 + 8 + 24 },
    { shelf: 'New releases', kept: 2, line: '+4 more', room: 2 * 40 + 8 + 24 },
    { shelf: 'Ready to watch at home', kept: 0, line: '6 films', room: 24 },
    { shelf: 'New releases', kept: 0, line: '6 films', room: 24 },
  ])('shows $kept whole posters and "$line" on $shelf', ({ shelf, kept, line, room }) => {
    layout(room);
    renderModule(moviesModule, { at: '/movies' });
    const list = screen.getByRole('list', { name: shelf });
    expect(within(list).queryAllByRole('listitem')).toHaveLength(kept);
    expect(screen.getAllByText(line, { exact: false }).length).toBeGreaterThan(0);
  });

  it('opens every film on the shelf from the line', async () => {
    layout(2 * 40 + 8 + 24);
    renderModule(moviesModule, { at: '/movies' });
    const homeLine = screen.getAllByRole('button', { name: /Show all 6 films/ }).at(0);
    expect(homeLine).toBeDefined();
    if (homeLine) await userEvent.click(homeLine);
    const sheet = await screen.findByRole('dialog', { name: 'Ready to watch at home' });
    expect(within(sheet).getByRole('button', { name: /The Quiet Harbor/ })).toBeVisible();
    expect(within(sheet).getAllByRole('button')).toHaveLength(7);
  });
});

describe('a poster with a long title', () => {
  it.each([
    { shelf: 'Ready to watch at home', title: 'Captain Biscuit and the Moon Boat' },
    { shelf: 'New releases', title: 'Last Train to Winter Hollow' },
  ])('opens $title from $shelf with the whole title', async ({ shelf, title }) => {
    renderModule(moviesModule, { at: '/movies' });
    const list = screen.getByRole('list', { name: shelf });
    await userEvent.click(within(list).getByRole('button', { name: new RegExp(title) }));
    const sheet = await screen.findByRole('dialog', { name: new RegExp(title) });
    expect(within(sheet).getByRole('heading', { name: title })).toBeVisible();
  });

  it('shows the whole title on a poster in the Friday picker, where a press picks the film', async () => {
    renderModule(moviesModule, { at: '/movies' });
    await userEvent.click(screen.getByRole('button', { name: 'Change the film' }));
    const dialog = await screen.findByRole('dialog', { name: 'Pick a film for Friday' });
    const heading = within(dialog).getByRole('heading', { name: /Captain Biscuit/ });
    expect(heading).toHaveTextContent('Captain Biscuit and the Moon Boat');
    expect(heading).not.toHaveAttribute('data-whole-on-tap');
  });
});

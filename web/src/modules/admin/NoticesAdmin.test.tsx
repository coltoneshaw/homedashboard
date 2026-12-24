import { act, screen, waitForElementToBeRemoved, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { moduleList } from '@/test/wireFixtures';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import type { Notice } from '@/lib/wire';
import { holdWrites } from '@/test/holdWrites';
import { person } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const garage: Notice = {
  id: 7,
  type: 'house.garage',
  module: 'house',
  subject: '',
  kind: 'standing',
  level: 'urgent',
  title: 'The garage is open',
  detail: '',
  count: 1,
  createdAt: '2026-12-14T08:00:00Z',
};

describe('NoticesAdmin', () => {
  it('lists what is up, takes one down, and says when nothing is', async () => {
    let up = [garage];
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: up }),
      'DELETE /notices/{id}': () => {
        up = [];
        return new Response(null, { status: 204 });
      },
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    const row = within(await screen.findByRole('list', { name: 'Notices that are up' }));
    expect(row.getByText('The garage is open')).toBeVisible();
    expect(row.getByText('Urgent')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Take down: The garage is open' }));
    expect(await screen.findByText('Nothing is up')).toBeVisible();
  });

  it('sends a test of each level', async () => {
    const sent: string[] = [];
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [] }),
      'POST /notices': () => {
        sent.push('test');
        return { ...garage, id: 8 + sent.length };
      },
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Send a test' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Send an urgent test' }));
    expect(sent).toHaveLength(2);
  });

  it('two quick taps on Take down send one request', async () => {
    let deletes = 0;
    let up = [garage];
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: up }),
      'DELETE /notices/{id}': () => {
        deletes += 1;
        up = [];
        return new Response(null, { status: 204 });
      },
    });
    const { release } = holdWrites();
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    const take = await screen.findByRole('button', { name: 'Take down: The garage is open' });
    // Two taps before the screen has drawn again: the row goes at once, so a slower second tap has nothing to hit.
    act(() => {
      take.click();
      take.click();
    });
    release();
    await waitForElementToBeRemoved(take);
    await screen.findByText('Nothing is up');
    expect(deletes).toBe(1);
    expect(screen.queryByText('That did not work')).toBeNull();
  });

  it.each([
    [403, 'This needs a parent.'],
    [422, 'That notice cannot be raised.'],
  ])('says why a test is refused with %i, and offers it again', async (status, sentence) => {
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [] }),
      'POST /notices': () => refuse(status, sentence),
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Send a test' }));
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByText('That did not work')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Send a test' })).toBeEnabled();
  });

  it.each([
    [403, 'This needs a parent.'],
    [422, 'That notice cannot be taken down.'],
  ])('says why a take down is refused with %i, and keeps the notice', async (status, sentence) => {
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [garage] }),
      'DELETE /notices/{id}': () => refuse(status, sentence),
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Take down: The garage is open' }),
    );
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByText('The garage is open')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Take down: The garage is open' })).toBeEnabled();
  });

  it('shows whose a notice is, with faces of the family only', async () => {
    stubApi({
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /people': () => ({
        people: [
          person({ id: 3, name: 'Fi', color: '#9be7b8', role: 'kid' }),
          person({ id: 4, name: 'Wren', color: '#cbb8ff', role: 'kid' }),
        ],
      }),
      'GET /notices': () => ({ notices: [{ ...garage, personIds: [3, 99, 4] }] }),
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    const row = within(await screen.findByRole('list', { name: 'Notices that are up' }));
    expect(await row.findByRole('group', { name: 'For Fi and Wren' })).toBeVisible();
  });
});

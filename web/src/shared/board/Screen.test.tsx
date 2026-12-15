import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { Screen } from './Screen';

const notice = {
  subject: '',
  kind: 'standing',
  level: 'attention',
  detail: '',
  count: 1,
  createdAt: '2026-12-14T08:00:00Z',
};

describe('Screen and the notices', () => {
  it('puts a count on the dock and on a face, and draws only moments over the screen', async () => {
    let up = [
      { ...notice, id: 1, type: 'meals.toBuy', module: 'meals', title: '2 to buy', count: 2 },
      {
        ...notice,
        id: 2,
        type: 'chores.left',
        module: 'chores',
        title: 'Jobs',
        count: 3,
        personId: 3,
      },
      {
        ...notice,
        id: 3,
        type: 'house.doorbell',
        module: 'house',
        kind: 'event',
        title: 'Someone is at the front door',
        detail: 'Front porch',
      },
    ];
    stubApi({
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () => json({ notices: up }),
      'DELETE /api/v1/notices/3': () => {
        up = up.filter((each) => each.id !== 3);
        return new Response(null, { status: 204 });
      },
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );

    const alerts = within(await screen.findByRole('region', { name: 'Alerts' }));
    expect(alerts.getByRole('status')).toHaveTextContent('Someone is at the front door');
    expect(alerts.getByRole('status')).toHaveTextContent('Front porch');
    // A count that only stands is not drawn over the screen.
    expect(alerts.queryByText('2 to buy')).not.toBeInTheDocument();

    expect(screen.getByRole('link', { name: /Meals/ })).toHaveTextContent('2 to look at');
    expect(screen.getByRole('link', { name: /Chores/ })).toHaveTextContent('3 to look at');
    expect(screen.getByRole('link', { name: /Today/ })).not.toHaveTextContent('to look at');

    await userEvent.click(
      screen.getByRole('button', { name: 'Got it: Someone is at the front door' }),
    );
    expect(screen.queryByRole('region', { name: 'Alerts' })).not.toBeInTheDocument();
  });

  it('draws an urgent notice as an alert, whatever kind it is', async () => {
    stubApi({
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () =>
        json({
          notices: [
            {
              ...notice,
              id: 4,
              type: 'house.garage',
              module: 'house',
              level: 'urgent',
              title: 'The garage is open',
            },
          ],
        }),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('The garage is open');
  });

  it('draws nothing over the screen when there is no server', () => {
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    expect(screen.getByText('The page')).toBeVisible();
    expect(screen.queryByRole('region', { name: 'Alerts' })).not.toBeInTheDocument();
  });
});

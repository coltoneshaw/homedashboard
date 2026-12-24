import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { moduleList } from '@/test/wireFixtures';
import { renderUi, stubApi } from '@/test/renderUi';
import { HousePage } from './HousePage';

// The tiles are drawn once the screen knows which widgets it may show.
const tilesDrawn = () => screen.findByRole('switch', { name: 'Kitchen lights' });

describe('HousePage', () => {
  it('shows the rooms, speakers, cameras, and house signals', async () => {
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    expect(screen.getByRole('heading', { name: 'House' })).toBeVisible();
    expect(screen.getByText('7 of 16 on')).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Kitchen lights' })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'Porch lights' })).not.toBeChecked();
    expect(screen.getByText('Jingle Bell Rock')).toBeVisible();
    expect(screen.getByText('Driveway')).toBeVisible();
    expect(screen.getByText('3 need a look')).toBeVisible();
  });

  it('turns a whole room off and on', async () => {
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    const kitchen = screen.getByRole('switch', { name: 'Kitchen lights' });
    await userEvent.click(kitchen);
    expect(kitchen).not.toBeChecked();
    expect(screen.getByText('5 of 16 on')).toBeVisible();
    await userEvent.click(kitchen);
    expect(within(kitchen).getByText('3 of 3 on')).toBeVisible();
    expect(screen.getByText('8 of 16 on')).toBeVisible();
  });

  it('sets the lights, the speakers and the locks with a scene', async () => {
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    await userEvent.click(screen.getByRole('button', { name: 'Bedtime' }));
    expect(screen.getByRole('button', { name: 'Bedtime' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText('3 of 16 on')).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Kitchen lights' })).not.toBeChecked();
    expect(screen.getByText('All quiet')).toBeVisible();
    expect(screen.getByText('Closed')).toBeVisible();
    expect(screen.getByText('1 need a look')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Everything off' }));
    expect(screen.getByText('0 of 16 on')).toBeVisible();
  });

  it('plays and pauses a speaker', async () => {
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    expect(screen.getByText('1 playing')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Play Living room' }));
    expect(screen.getByText('2 playing')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Pause Living room' }));
    await userEvent.click(screen.getByRole('button', { name: 'Pause Kitchen' }));
    expect(screen.getByText('All quiet')).toBeVisible();
  });

  it('clears what needs a look as each thing is dealt with', async () => {
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    await userEvent.click(screen.getByRole('button', { name: 'Close the garage' }));
    expect(screen.getByText('2 need a look')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Lock the back door' }));
    await userEvent.click(screen.getByRole('button', { name: 'Moved it' }));
    expect(screen.getByText('Running. 50 minutes left')).toBeVisible();
    expect(screen.getByText('All good')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Warmer' }));
    expect(screen.getByText('Heating to 71°')).toBeVisible();
  });

  it('opens the lights full screen to switch one light', async () => {
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    await userEvent.click(screen.getByRole('button', { name: 'Open Lights full screen' }));
    const sheet = await screen.findByRole('dialog', { name: /Lights/ });
    const porch = within(sheet).getByRole('switch', { name: 'Porch: Porch light' });
    expect(porch).not.toBeChecked();
    await userEvent.click(porch);
    expect(porch).toBeChecked();
    expect(within(sheet).getByText('8 of 16 on')).toBeVisible();
  });

  it('carries what is up for a tile as its count, and nothing from a module that is off', async () => {
    const notice = {
      subject: '',
      kind: 'standing',
      level: 'attention',
      detail: '',
      createdAt: '2026-12-14T08:00:00Z',
    } as const;
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({
        notices: [
          { ...notice, id: 1, type: 'house.doorbell', module: 'house', title: 'Bell', count: 2 },
          { ...notice, id: 2, type: 'house.garage', module: 'house', title: 'Garage', count: 1 },
          { ...notice, id: 3, type: 'garden.gnome', module: 'garden', title: 'Gnome', count: 9 },
        ],
      }),
    });
    renderUi(<HousePage />, { route: '/house' });
    await tilesDrawn();
    expect(await screen.findByText('2 to do')).toBeInTheDocument();
    expect(screen.getByText('1 to do')).toBeInTheDocument();
    // The dock adds up the house's own, and a module nobody has says nothing.
    expect(screen.getByRole('link', { name: /House/ })).toHaveTextContent('3 to look at');
    expect(screen.queryByText(/9 to/)).not.toBeInTheDocument();
  });
});

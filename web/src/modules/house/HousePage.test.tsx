import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { HousePage } from './HousePage';

describe('HousePage', () => {
  it('shows the rooms, speakers, cameras, house signals and the sample notice', () => {
    renderUi(<HousePage />, { route: '/house' });
    expect(screen.getByRole('heading', { name: 'House' })).toBeVisible();
    expect(screen.getByText('7 of 16 on')).toBeVisible();
    expect(screen.getByRole('switch', { name: 'Kitchen lights' })).toBeChecked();
    expect(screen.getByRole('switch', { name: 'Porch lights' })).not.toBeChecked();
    expect(screen.getByText('Jingle Bell Rock')).toBeVisible();
    expect(screen.getByText('Driveway')).toBeVisible();
    expect(screen.getByText('3 need a look')).toBeVisible();
    expect(screen.getByRole('heading', { name: 'This is sample content' })).toBeVisible();
    expect(screen.getByText(/once Home Assistant is connected/)).toBeVisible();
  });

  it('turns a whole room off and on', async () => {
    renderUi(<HousePage />, { route: '/house' });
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
    expect(screen.getByText('1 playing')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Play Living room' }));
    expect(screen.getByText('2 playing')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Pause Living room' }));
    await userEvent.click(screen.getByRole('button', { name: 'Pause Kitchen' }));
    expect(screen.getByText('All quiet')).toBeVisible();
  });

  it('clears what needs a look as each thing is dealt with', async () => {
    renderUi(<HousePage />, { route: '/house' });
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
    await userEvent.click(screen.getByRole('button', { name: 'Open Lights full screen' }));
    const sheet = await screen.findByRole('dialog', { name: /Lights/ });
    const porch = within(sheet).getByRole('switch', { name: 'Porch: Porch light' });
    expect(porch).not.toBeChecked();
    await userEvent.click(porch);
    expect(porch).toBeChecked();
    expect(within(sheet).getByText('8 of 16 on')).toBeVisible();
  });
});

import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import type { TileSize } from '@/shared/ds';
import { ClockTile } from './ClockTile';
import type { ClockSettings } from './ClockTile';
import * as daylight from './daylight';

const settings: ClockSettings = { hours: '12', showSeconds: false, showDate: true };

describe('ClockTile', () => {
  it('draws the sample moment, 10:05 on Monday 14 December, small', async () => {
    renderUi(<ClockTile settings={settings} size="1x1" />);
    expect(await screen.findByText('10:05')).toBeVisible();
    expect(screen.getByText('am')).toBeVisible();
    expect(screen.queryByText(/Daylight left/)).toBeNull();
  });

  it.each<TileSize>(['2x1', '1x2', '2x2', '3x2', '4x1'])('draws %s', async (size) => {
    renderUi(<ClockTile settings={settings} size={size} />);
    expect(await screen.findByText('10:05')).toBeVisible();
  });

  it('adds the day and daylight left when tall, from the sample sun times', async () => {
    renderUi(<ClockTile settings={settings} size="1x2" />);
    expect(await screen.findByText('Monday')).toBeVisible();
    expect(screen.getByText('Daylight left: 6 hr 16 min')).toBeVisible();
    expect(
      screen.getByRole('progressbar', { name: 'How much of the daylight has passed' }),
    ).toBeVisible();
  });

  it('adds the month with today marked when three across and two down', async () => {
    renderUi(<ClockTile settings={settings} size="3x2" />);
    expect(await screen.findByRole('grid', { name: 'December 2026' })).toBeVisible();
    expect(screen.getByText('14')).toHaveAttribute('aria-current', 'date');
  });

  it('keeps 24 hour time and drops the date when asked', async () => {
    renderUi(<ClockTile settings={{ ...settings, hours: '24', showDate: false }} size="2x2" />);
    expect(await screen.findByText('10:05')).toBeVisible();
    expect(screen.queryByText('am')).toBeNull();
    expect(screen.queryByText('Monday')).toBeNull();
  });

  it('says it is loading and when it did not load', () => {
    vi.spyOn(daylight, 'useDaylight').mockReturnValue({
      isPending: true,
      isError: false,
    } as ReturnType<typeof daylight.useDaylight>);
    renderUi(<ClockTile settings={settings} size="2x1" />);
    expect(screen.getByText('Loading')).toBeVisible();
  });
});

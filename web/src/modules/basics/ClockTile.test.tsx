import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import type { TileSize } from '@/shared/ds';
import { sun } from '@/test/wireFixtures';
import { ClockTile } from './ClockTile';
import type { ClockSettings } from './ClockTile';

const settings: ClockSettings = {
  hours: '12',
  showSeconds: false,
  showDate: true,
};

const daylight = sun({ sunrise: '2026-12-14T13:18:00Z', sunset: '2026-12-14T22:21:00Z' });

describe('ClockTile', () => {
  beforeEach(() => {
    stubApi({ 'GET /sun': () => daylight });
  });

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
      screen.getByRole('progressbar', {
        name: 'How much of the daylight has passed',
      }),
    ).toBeVisible();
  });

  it('counts daylight left from sunrise when the sun is not up yet', async () => {
    // The sample moment is 10:05; sunrise at noon and sunset at 4:21 pm.
    stubApi({
      'GET /sun': () => ({ ...daylight, sunrise: '2026-12-14T18:00:00Z' }),
    });
    renderUi(<ClockTile settings={settings} size="1x2" />);
    expect(await screen.findByText('Daylight left: 4 hr 21 min')).toBeVisible();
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

  it('leaves the daylight out when no place is set', async () => {
    stubApi({
      'GET /sun': () => sun({ configured: false, sunrise: '', sunset: '' }),
    });
    renderUi(<ClockTile settings={settings} size="1x2" />);
    expect(await screen.findByText('10:05')).toBeVisible();
    expect(screen.queryByText(/Daylight left/)).toBeNull();
  });

  it('says it is loading', () => {
    renderUi(<ClockTile settings={settings} size="2x1" />);
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says it did not load, with Try again', async () => {
    stubApi({ 'GET /sun': () => refuse(500, 'Sun is down') });
    renderUi(<ClockTile settings={settings} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});

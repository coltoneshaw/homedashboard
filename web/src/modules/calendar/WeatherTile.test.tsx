import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import type { TileSize } from '@/shared/ds';
import { sampleWeather } from './weatherReading';
import { weatherWidget } from './widgets';
import { WeatherTile } from './WeatherTile';
import type { WeatherSettings } from './WeatherTile';

const settings: WeatherSettings = {
  place: 'Home',
  units: 'F',
  showForecast: true,
};

describe('WeatherTile', () => {
  it('shows the label when set and none when empty', async () => {
    stubApi({ 'GET /weather': () => sampleWeather });
    const { unmount } = renderUi(
      <WeatherTile settings={{ ...settings, place: 'Gran' }} size="2x2" />,
    );
    expect(await screen.findByText('Gran')).toBeTruthy();
    unmount();
    renderUi(<WeatherTile settings={{ ...settings, place: '' }} size="2x2" />);
    expect(await screen.findAllByText('34°')).not.toHaveLength(0);
    expect(screen.queryByText('Gran')).toBeNull();
  });

  it('offers an optional label, empty until set', () => {
    const field = weatherWidget.fields.find((f) => f.key === 'place');
    expect(field?.label).toBe('Label');
  });

  beforeEach(() => {
    stubApi({ 'GET /weather': () => sampleWeather });
  });

  it.each<[TileSize, string[], string[]]>([
    ['1x1', ['34°', 'Cloudy'], ['Wind', 'Wed']],
    ['2x1', ['34°', 'High 38°, low 27°', '60% chance of rain'], ['Wed']],
    ['1x2', ['Coats and boots today. Bring an umbrella.', 'Feels like'], ['Wed']],
    ['3x2', ['Wed', 'Fri', 'Feels like 28°'], []],
  ])('draws %s with what fits', async (size, shown, hidden) => {
    renderUi(<WeatherTile settings={settings} size={size} />);
    expect(await screen.findAllByText('34°')).not.toHaveLength(0);
    for (const words of shown)
      expect(screen.getAllByText(new RegExp(words)).length).toBeGreaterThan(0);
    for (const words of hidden) expect(screen.queryByText(words)).toBeNull();
  });

  it.each<[TileSize, boolean]>([
    ['1x1', true],
    ['1x2', true],
    ['2x1', false],
    ['3x2', false],
  ])('stacks the icon and temperature at %s only when one cell wide', async (size, stacked) => {
    renderUi(<WeatherTile settings={settings} size={size} />);
    const hero = await screen.findByTestId('weather-hero');
    expect(hero.dataset['stacked'] === 'true').toBe(stacked);
  });

  it('shows Celsius and hides the days when asked', async () => {
    renderUi(
      <WeatherTile settings={{ ...settings, units: 'C', showForecast: false }} size="3x2" />,
    );
    expect(await screen.findAllByText('1°')).not.toHaveLength(0);
    expect(screen.queryByText('Wed')).toBeNull();
  });

  it('says it is loading', () => {
    renderUi(<WeatherTile settings={settings} size="2x1" />);
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says it has no forecast when the source is not connected', async () => {
    stubApi({ 'GET /weather': () => ({ ...sampleWeather, connected: false }) });
    renderUi(<WeatherTile settings={settings} size="2x1" />);
    expect(await screen.findByText('No forecast yet')).toBeVisible();
  });

  it('says it did not load, with the message and Try again', async () => {
    stubApi({ 'GET /weather': () => refuse(500, 'Weather is down') });
    renderUi(<WeatherTile settings={settings} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByText('Weather is down')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});

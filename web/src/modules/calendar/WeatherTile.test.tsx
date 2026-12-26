import { screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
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
    ['1x1', false],
    ['1x2', true],
    ['2x1', false],
    ['3x2', false],
  ])(
    'stacks the icon and temperature at %s only when one cell wide and tall',
    async (size, stacked) => {
      renderUi(<WeatherTile settings={settings} size={size} />);
      const hero = await screen.findByTestId('weather-hero');
      expect(hero.dataset['stacked'] === 'true').toBe(stacked);
    },
  );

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

/*
jsdom has no layout: a column is `room` tall and what it holds is as tall as
the parts drawn in it (the hours, the details, the advice), 30 each over 40.
A column that holds more than its room is cut and gives a part up.
*/
describe('WeatherTile on a tile with less height than its face', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([
    { room: 200, hours: true, details: true, advice: true },
    { room: 100, hours: false, details: true, advice: true },
    { room: 70, hours: false, details: false, advice: true },
    { room: 40, hours: false, details: false, advice: false },
  ])('at room $room keeps hours $hours, details $details, advice $advice', async (expected) => {
    stubApi({ 'GET /weather': () => sampleWeather });
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(expected.room);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      const words = this.textContent;
      return (
        40 +
        (this.querySelector('[aria-label="Next hours"]') ? 30 : 0) +
        (words.includes('Feels like') ? 30 : 0) +
        (words.includes('Coats and boots') ? 30 : 0)
      );
    });
    renderUi(<WeatherTile settings={settings} size="1x2" />);
    expect(await screen.findAllByText('34°')).not.toHaveLength(0);
    expect(screen.queryByLabelText('Next hours') !== null).toBe(expected.hours);
    expect(screen.queryByText('Feels like') !== null).toBe(expected.details);
    expect(screen.queryByText(/Coats and boots/) !== null).toBe(expected.advice);
  });
});

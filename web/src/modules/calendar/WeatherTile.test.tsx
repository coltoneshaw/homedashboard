import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import type { TileSize } from '@/shared/ds';
import * as useWeatherModule from './useWeather';
import { WeatherTile } from './WeatherTile';
import type { WeatherSettings } from './WeatherTile';

const settings: WeatherSettings = { place: 'Home', units: 'F', showForecast: true };

describe('WeatherTile', () => {
  it.each<[TileSize, string[], string[]]>([
    ['1x1', ['34°', 'Cloudy'], ['Wind', 'Wed']],
    ['2x1', ['34°', 'High 38°, low 27°', 'Snow after 4'], ['Wed']],
    ['1x2', ['Coats and boots today. Bring an umbrella for pickup.', 'Feels like'], ['Wed']],
    ['3x2', ['Wed', 'Fri', 'Feels like 28°'], []],
  ])('draws %s with what fits', async (size, shown, hidden) => {
    renderUi(<WeatherTile settings={settings} size={size} />);
    expect(await screen.findAllByText('34°')).not.toHaveLength(0);
    for (const words of shown)
      expect(screen.getAllByText(new RegExp(words)).length).toBeGreaterThan(0);
    for (const words of hidden) expect(screen.queryByText(words)).toBeNull();
  });

  it('shows Celsius and hides the days when asked', async () => {
    renderUi(
      <WeatherTile settings={{ ...settings, units: 'C', showForecast: false }} size="3x2" />,
    );
    expect(await screen.findAllByText('1°')).not.toHaveLength(0);
    expect(screen.queryByText('Wed')).toBeNull();
  });

  it('says it is loading', () => {
    vi.spyOn(useWeatherModule, 'useWeather').mockReturnValue({
      isPending: true,
      isError: false,
    } as ReturnType<typeof useWeatherModule.useWeather>);
    renderUi(<WeatherTile settings={settings} size="2x1" />);
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says it did not load, with the message and Try again', () => {
    vi.spyOn(useWeatherModule, 'useWeather').mockReturnValue({
      isPending: false,
      isError: true,
      error: new Error('Weather is down'),
      refetch: vi.fn(),
    } as unknown as ReturnType<typeof useWeatherModule.useWeather>);
    renderUi(<WeatherTile settings={settings} size="2x1" />);
    expect(screen.getByText('This did not load')).toBeVisible();
    expect(screen.getByText('Weather is down')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});

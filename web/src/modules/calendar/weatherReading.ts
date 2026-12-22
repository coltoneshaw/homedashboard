import { minutesOf, weekdayName } from '@/lib/dates';
import type { Weather } from '@/lib/wire';

export type Sky = Weather['sky'];

/**
The weather as the tile draws it: the server's reading in words. Temperatures
stay in degrees Fahrenheit; the tile converts for its setting.
*/
export interface WeatherReading {
  summary: string;
  temp: number;
  feels: number;
  sky: Sky;
  high: number;
  low: number;
  /**
  A short line about the rain, for the wide tile.
  */
  note: string;
  /**
  What to wear or bring, worked out from the reading.
  */
  advice: string;
  wind: string;
  humidity: string;
  rain: string;
  hours: readonly { at: string; sky: Sky; temp: number }[];
  days: readonly { day: string; sky: Sky; high: number; low: number }[];
}

const NOON = 12;

/**
"9am", "1pm": an hour the server sent, in the household's zone.
*/
function hourWords(instant: string, timezone: string) {
  const hour = Math.floor(minutesOf(instant, timezone) / 60);
  return `${hour % NOON === 0 ? NOON : hour % NOON}${hour < NOON ? 'am' : 'pm'}`;
}

const COLD = 40;
const HOT = 85;
const LIKELY_RAIN = 50;

function adviceFor(weather: Weather) {
  const words: string[] = [];
  if (weather.feelsF <= COLD) words.push('Coats and boots today.');
  else if (weather.feelsF >= HOT) words.push('Hot out: light clothes and water.');
  else words.push('A jacket is plenty today.');
  if (weather.rainPct >= LIKELY_RAIN) words.push('Bring an umbrella.');
  return words.join(' ');
}

/**
Turns what GET /weather sends into what the tile draws.
*/
export function readingFrom(weather: Weather, timezone: string): WeatherReading {
  return {
    summary: weather.summary,
    temp: weather.tempF,
    feels: weather.feelsF,
    sky: weather.sky,
    high: weather.highF,
    low: weather.lowF,
    note: `${weather.rainPct}% chance of rain`,
    advice: adviceFor(weather),
    wind: `${weather.windMph} mph`,
    humidity: `${weather.humidityPct}%`,
    rain: `${weather.rainPct}% today`,
    hours: weather.hours.map((hour, index) => ({
      at: index === 0 ? 'Now' : hourWords(hour.at, timezone),
      sky: hour.sky,
      temp: hour.tempF,
    })),
    days: weather.days.map((day) => ({
      day: weekdayName(day.date).slice(0, 3),
      sky: day.sky,
      high: day.highF,
      low: day.lowF,
    })),
  };
}

/**
A made-up reading for the gallery's preview and the tests.
*/
export const sampleWeather: Weather = {
  connected: true,
  observedAt: '2026-12-14T16:00:00Z',
  tempF: 34,
  feelsF: 28,
  sky: 'cloud',
  summary: 'Cloudy',
  highF: 38,
  lowF: 27,
  windMph: 12,
  humidityPct: 71,
  rainPct: 60,
  hours: [
    { at: '2026-12-14T16:00:00Z', sky: 'cloud', tempF: 34 },
    { at: '2026-12-14T17:00:00Z', sky: 'cloud', tempF: 35 },
    { at: '2026-12-14T19:00:00Z', sky: 'cloud', tempF: 36 },
    { at: '2026-12-14T21:00:00Z', sky: 'rain', tempF: 37 },
    { at: '2026-12-14T23:00:00Z', sky: 'rain', tempF: 36 },
    { at: '2026-12-15T01:00:00Z', sky: 'rain', tempF: 33 },
  ],
  days: [
    { date: '2026-12-16', sky: 'cloud', highF: 36, lowF: 28 },
    { date: '2026-12-17', sky: 'rain', highF: 40, lowF: 33 },
    { date: '2026-12-18', sky: 'sun', highF: 42, lowF: 30 },
    { date: '2026-12-19', sky: 'sun', highF: 45, lowF: 31 },
    { date: '2026-12-20', sky: 'cloud', highF: 39, lowF: 29 },
  ],
};

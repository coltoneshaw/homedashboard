/**
The weather as the weather tile draws it. This stands in for the wire type
Todd's endpoint (COL-219) will send; when it merges, `WeatherReading` is
replaced by that type and `useWeather` calls the route. Temperatures are in
degrees Fahrenheit, as the server keeps them; the tile converts for its
setting.
*/
export type Sky = 'sun' | 'cloud' | 'rain';

export interface WeatherReading {
  summary: string;
  temp: number;
  feels: number;
  sky: Sky;
  high: number;
  low: number;
  /**
  A short line about what is coming: "Snow after 4".
  */
  note: string;
  /**
  What to wear or bring.
  */
  advice: string;
  wind: string;
  humidity: string;
  rain: string;
  hours: readonly { at: string; sky: Sky; temp: number }[];
  days: readonly { day: string; sky: Sky; high: number; low: number }[];
}

/**
The reading the seeded household has until the endpoint is merged, and what
the gallery's preview draws.
*/
export const sampleReading: WeatherReading = {
  summary: 'Cloudy',
  temp: 34,
  feels: 28,
  sky: 'cloud',
  high: 38,
  low: 27,
  note: 'Snow after 4',
  advice: 'Coats and boots today. Bring an umbrella for pickup.',
  wind: '12 mph',
  humidity: '71%',
  rain: '60% after 1pm',
  hours: [
    { at: 'Now', sky: 'cloud', temp: 34 },
    { at: '9am', sky: 'cloud', temp: 35 },
    { at: '11am', sky: 'cloud', temp: 36 },
    { at: '1pm', sky: 'rain', temp: 37 },
    { at: '3pm', sky: 'rain', temp: 36 },
    { at: '5pm', sky: 'rain', temp: 33 },
  ],
  days: [
    { day: 'Wed', sky: 'cloud', high: 36, low: 28 },
    { day: 'Thu', sky: 'rain', high: 40, low: 33 },
    { day: 'Fri', sky: 'sun', high: 42, low: 30 },
    { day: 'Sat', sky: 'sun', high: 45, low: 31 },
    { day: 'Sun', sky: 'cloud', high: 39, low: 29 },
  ],
};

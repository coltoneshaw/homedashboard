import { Flex, Group, SimpleGrid, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconCloud, IconCloudRain, IconSun } from '@tabler/icons-react';
import { useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Icon, Text, tileSpan, Title, useDropsWhenCut } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useWeather } from './useWeather';
import { readingFrom, sampleWeather } from './weatherReading';
import type { Sky, WeatherReading } from './weatherReading';

/**
What a parent sets on a weather tile.
*/
export interface WeatherSettings {
  place: string;
  units: 'C' | 'F';
  showForecast: boolean;
}

const skyIcons = {
  sun: IconSun,
  cloud: IconCloud,
  rain: IconCloudRain,
} as const;
const skyWords: Record<Sky, string> = {
  sun: 'Sunny',
  cloud: 'Cloudy',
  rain: 'Rain',
};

const degrees = (value: number, units: 'C' | 'F') =>
  `${units === 'C' ? Math.round(((value - 32) * 5) / 9) : value}°`;

/**
The cells the tile really has. On a phone the grid is one column, so a tile
is never more than one across and its content stacks.
*/
function useSpan(size: TileSize) {
  const isPhone = useMediaQuery('(max-width: 48em)');
  const span = tileSpan(size);
  return { cols: isPhone ? 1 : span.cols, rows: span.rows, asked: span.cols };
}

/**
Weather with an opinion: the icon and temperature are the hero and grow with
the tile. Wide adds the summary and high and low; tall adds what to wear, the
next hours and the details; three across adds the days after.
*/
function WeatherFace({
  reading,
  size,
  settings,
}: {
  reading: WeatherReading;
  size: TileSize;
  settings: WeatherSettings;
}) {
  const { cols, rows, asked } = useSpan(size);
  const { units } = settings;
  const isTall = rows >= 2;
  // A tile with less height than its face gives up whole things, last first: the days, the hours, the details, the advice, the note.
  const { ref, level } = useDropsWhenCut<HTMLDivElement>(
    `${size}/${settings.units}/${String(settings.showForecast)}/${reading.summary}`,
    5,
  );
  const isStrip = rows === 1 && cols >= 4;
  // One cell: the temperature is the point, the sky a small mark beside it.
  const isOneCell = cols < 2 && !isTall;
  const isStacked = cols < 2 && !isOneCell;
  const temperaturePx = (isTall ? [80, 100, 130] : [68, 88, 88])[Math.min(cols, 3) - 1] ?? 68;
  const hourCount = [4, 5, 6][Math.min(cols, 3) - 1] ?? 4;
  const adviceSize = (['md', 'lg', 'xl'] as const)[Math.min(cols, 3) - 1] ?? 'md';
  const days =
    isTall && asked >= 3 && settings.showForecast && level < 1 ? reading.days.slice(0, 5) : [];
  const details = [
    { name: 'Feels like', value: degrees(reading.feels, units) },
    { name: 'Wind', value: reading.wind },
    { name: 'Humidity', value: reading.humidity },
    { name: 'Rain', value: reading.rain },
  ];
  return (
    <Stack ref={ref} gap="md" flex={1} mih={0} justify="space-between">
      <Group
        gap="md"
        align={isStacked ? 'flex-start' : 'center'}
        wrap={isStacked ? 'wrap' : 'nowrap'}
        data-testid="weather-hero"
        data-stacked={isStacked ? 'true' : undefined}
      >
        <Icon of={skyIcons[reading.sky]} size={isOneCell ? 'xl' : 'hero'} label={reading.summary} />
        <Title order={1} fz={temperaturePx} lh={1}>
          {degrees(reading.temp, units)}
        </Title>
        {cols >= 2 ? (
          <Stack gap={0}>
            <Text kind="strong" size={isTall && cols >= 3 ? 'xl' : 'lg'}>
              {reading.summary}
            </Text>
            <Text tone="quiet" size={isTall && cols >= 3 ? 'lg' : 'md'}>
              High {degrees(reading.high, units)}, low {degrees(reading.low, units)}
            </Text>
            {isTall && cols >= 3 ? (
              <Text tone="quiet">
                Feels like {degrees(reading.feels, units)} · Wind {reading.wind} · Humidity{' '}
                {reading.humidity}
              </Text>
            ) : null}
          </Stack>
        ) : null}
        {isStrip ? (
          <Group gap="xl" wrap="nowrap" ml="xl" style={{ flex: 1 }} justify="space-around">
            {reading.hours.slice(0, 5).map((hour) => (
              <Stack key={hour.at} gap="xs" align="center">
                <Text size="sm" tone="quiet">
                  {hour.at}
                </Text>
                <Icon of={skyIcons[hour.sky]} size="xl" label={skyWords[hour.sky]} />
                <Text kind="strong">{degrees(hour.temp, units)}</Text>
              </Stack>
            ))}
          </Group>
        ) : null}
      </Group>
      {cols < 2 ? (
        <Stack gap={0}>
          <Text kind="strong" size="lg">
            {reading.summary}
          </Text>
          {isTall ? null : (
            <Text tone="quiet">
              High {degrees(reading.high, units)}, low {degrees(reading.low, units)}
            </Text>
          )}
        </Stack>
      ) : null}
      {isTall && level < 4 ? (
        <Text size={adviceSize} kind="strong">
          {reading.advice}
        </Text>
      ) : null}
      {!isTall && !isStrip && cols >= 2 && level < 5 ? <Text size="lg">{reading.note}</Text> : null}
      {isTall && cols < 3 && level < 3 ? (
        <SimpleGrid cols={cols >= 2 ? 4 : 2} spacing="xs">
          {details.slice(0, cols >= 2 ? 4 : 2).map((detail) => (
            <Stack key={detail.name} gap={0}>
              <Text size="xs" tone="quiet">
                {detail.name}
              </Text>
              <Text kind="strong">{detail.value}</Text>
            </Stack>
          ))}
        </SimpleGrid>
      ) : null}
      <Flex direction={cols >= 3 ? 'row' : 'column'} gap="xl" align="flex-start">
        {isTall && level < 2 ? (
          <Group
            gap="md"
            wrap="nowrap"
            grow
            style={{ flex: 1 }}
            role="list"
            aria-label="Next hours"
          >
            {reading.hours.slice(0, cols >= 3 && days.length > 0 ? 4 : hourCount).map((hour) => (
              <Stack key={hour.at} gap="xs" align="center" role="listitem">
                <Text size="sm" tone="quiet">
                  {hour.at}
                </Text>
                <Icon of={skyIcons[hour.sky]} size="xl" label={skyWords[hour.sky]} />
                <Text kind="strong" size={cols >= 3 ? 'lg' : 'md'}>
                  {degrees(hour.temp, units)}
                </Text>
              </Stack>
            ))}
          </Group>
        ) : null}
        {days.length > 0 ? (
          <Group
            gap="md"
            wrap="nowrap"
            grow
            style={{ flex: 1 }}
            role="list"
            aria-label="Days after today"
          >
            {days.map((day) => (
              <Stack key={day.day} gap="xs" align="center" role="listitem">
                <Text size="sm" tone="quiet">
                  {day.day}
                </Text>
                <Icon of={skyIcons[day.sky]} size="xl" label={skyWords[day.sky]} />
                <Text kind="strong" size={cols >= 3 ? 'lg' : 'md'}>
                  {degrees(day.high, units)}
                </Text>
                <Text size="sm" tone="quiet">
                  {degrees(day.low, units)}
                </Text>
              </Stack>
            ))}
          </Group>
        ) : null}
      </Flex>
    </Stack>
  );
}

/**
The weather tile: today's reading for the household's place.
*/
export function WeatherTile({ settings, size }: WidgetProperties<WeatherSettings>) {
  const query = useWeather();
  const { timezone } = useNow();
  return (
    <WidgetTile
      label="Weather"
      hint={settings.place}
      query={query}
      isEmpty={(weather) => !weather.connected}
      emptyTitle="No forecast yet"
      emptyDetail="The forecast has nothing for this place today."
    >
      {(weather) => (
        <WeatherFace reading={readingFrom(weather, timezone)} size={size} settings={settings} />
      )}
    </WidgetTile>
  );
}

const previewReading = readingFrom(sampleWeather, 'America/Chicago');

/**
The weather tile with a made-up reading, for the gallery.
*/
export function WeatherPreview({ size = '2x2' }: { size?: TileSize }) {
  return (
    <WidgetTile label="Weather" hint="">
      <WeatherFace
        reading={previewReading}
        size={size}
        settings={{ place: '', units: 'F', showForecast: true }}
      />
    </WidgetTile>
  );
}

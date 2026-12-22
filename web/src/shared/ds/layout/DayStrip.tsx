import { Box, Group } from '@mantine/core';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './DayStrip.module.css';

/**
One thing on the strip: a name and the stretches of the day it shows, in
hours from midnight ([6, 9] is 6:00 to 9:00).
*/
export interface DayStripBar {
  id: string;
  label: string;
  runs: readonly (readonly [number, number])[];
}

interface DayStripProperties {
  title?: string;
  hint?: string;
  bars: readonly DayStripBar[];
  /**
  Minutes since midnight: where the line for now stands.
  */
  now: number;
}

// Each bar takes the next of five colours in turn, so the key under the strip tells them apart.
const SWATCHES = 5;
const HOURS = [0, 6, 12, 18, 24];

const percent = (hours: number) => `${(hours / 24) * 100}%`;

/**
A day as one strip of 24 hours, for arranging: which tiles show when, with a
line for now. A tile with times shows as a painted bar; one that always
shows is not on it.
*/
export function DayStrip({
  title = 'The wall today',
  hint = 'What is showing, hour by hour',
  bars,
  now,
}: DayStripProperties) {
  return (
    <Panel kind="surface" p="md" aria-label={title}>
      <Group justify="space-between" mb="xs">
        <Text kind="label" size="sm">
          {title}
        </Text>
        <Text size="sm" tone="quiet">
          {hint}
        </Text>
      </Group>
      <Box className={pick(classes, 'track')}>
        {bars.flatMap((bar, index) =>
          bar.runs.map(([from, to]) => (
            <Box
              key={`${bar.id}:${from}`}
              role="img"
              aria-label={`${bar.label}, ${from} to ${to}`}
              className={pick(classes, 'bar')}
              data-swatch={index % SWATCHES}
              style={{ left: percent(from), width: percent(to - from) }}
            />
          )),
        )}
        <Box
          role="img"
          aria-label="Now"
          className={pick(classes, 'now')}
          style={{ left: percent(now / 60) }}
        />
      </Box>
      <Group gap="md" mt="sm">
        {bars.map((bar, index) => (
          <Group key={bar.id} gap="xs" wrap="nowrap">
            <Box className={pick(classes, 'swatch')} data-swatch={index % SWATCHES} />
            <Text size="sm">{bar.label}</Text>
          </Group>
        ))}
      </Group>
      <Group justify="space-between" mt="xs">
        {HOURS.map((hour) => (
          <Text key={hour} size="xs" tone="quiet">{`${hour}:00`}</Text>
        ))}
      </Group>
    </Panel>
  );
}

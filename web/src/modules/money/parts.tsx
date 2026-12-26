import { Box, Group } from '@mantine/core';
import { pick, Text } from '@/shared/ds';
import classes from './Money.module.css';

/**
A big number with its word beside it: "71% used".
*/
export function Big({
  value,
  small,
  isCompact = false,
}: {
  value: string;
  small: string;
  /**
  A smaller number, for a tile short on room.
  */
  isCompact?: boolean;
}) {
  return (
    <Group gap="sm" align="baseline" wrap="nowrap">
      <Box className={pick(classes, 'big')} mod={{ compact: isCompact }}>
        {value}
      </Box>
      <Text kind="strong" size="md">
        {small}
      </Text>
    </Group>
  );
}

/**
A thin bar, 6 tall, with marks 12 tall: today, the limit.
*/
export function ThinBar({
  value,
  scale = 100,
  color,
  marks = [],
  label,
  track,
}: {
  track?: string;
  value: number;
  scale?: number;
  color: string;
  marks?: readonly { at: number; color: string }[];
  label: string;
}) {
  return (
    <Box
      className={pick(classes, 'bar')}
      role="img"
      aria-label={label}
      style={{ ['--track' as string]: track ?? `color-mix(in srgb, ${color} 22%, transparent)` }}
    >
      <Box
        className={pick(classes, 'fill')}
        style={{ width: `${(Math.min(value, scale) / scale) * 100}%`, background: color }}
      />
      {marks.map((mark) => (
        <Box
          key={mark.at}
          className={pick(classes, 'mark')}
          style={{ left: `${(mark.at / scale) * 100}%`, background: mark.color }}
        />
      ))}
    </Box>
  );
}

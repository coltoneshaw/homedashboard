import { Group, Stack, Text, Title } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './Countdown.module.css';

interface BigNumberProperties {
  /**
  The number to read from across the room: "42%", "12".
  */
  big: string;
  /**
  What it is a number of: "of 20 books", "of the way".
  */
  small: string;
}

/**
A goal as one big number, for a goal that only needs a glance.
*/
export function BigNumber({ big, small }: BigNumberProperties) {
  return (
    <Group gap="md" align="center" wrap="nowrap">
      <Title order={1} className={pick(classes, 'count')}>
        {big}
      </Title>
      <Stack gap={0}>
        <Text fw={700}>{small}</Text>
      </Stack>
    </Group>
  );
}

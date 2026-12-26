import { Group, Stack } from '@mantine/core';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import classes from './Countdown.module.css';

interface CountdownProperties {
  /**
  How many to go.
  */
  count: number;
  /**
  What is being counted: "sleeps".
  */
  unit: string;
  /**
  What it is counting down to: "until Christmas".
  */
  until: string;
}

/**
A big number to look forward to, for "look forward" goals. In a Filling
with large steps the words grow too, and go under the number in a narrow tile.
*/
export function Countdown({ count, unit, until }: CountdownProperties) {
  return (
    <Group gap="md" align="center" wrap="nowrap" data-wraps>
      <Title order={1} isHeading={false} className={pick(classes, 'count')}>
        {count}
      </Title>
      <Stack gap={0}>
        <Title order={3} data-grows="words">
          {unit}
        </Title>
        <Text tone="quiet" data-grows="detail">
          {until}
        </Text>
      </Stack>
    </Group>
  );
}

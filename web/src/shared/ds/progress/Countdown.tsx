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
A big number to look forward to, for "look forward" goals. In a narrow
tile the words go under the number, on two lines at most.
*/
export function Countdown({ count, unit, until }: CountdownProperties) {
  return (
    <Group gap="md" style={{ rowGap: 0 }} align="center" wrap="wrap">
      <Title order={1} isHeading={false} className={pick(classes, 'count')}>
        {count}
      </Title>
      <Stack gap={0}>
        <Title order={3} data-grows="words">
          {unit}
        </Title>
        <Text tone="quiet" lineClamp={2} data-grows="detail">
          {until}
        </Text>
      </Stack>
    </Group>
  );
}

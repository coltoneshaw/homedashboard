import { Group, Stack } from '@mantine/core';
import { Figure } from '../base/Figure';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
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
A goal as one big number, for a goal that only needs a glance. The number
is a `Figure`, so it hides with the rest of the screen's numbers.
*/
export function BigNumber({ big, small }: BigNumberProperties) {
  return (
    <Group gap="md" align="center" wrap="nowrap">
      <Title order={1} phone="bigNumber" className={pick(classes, 'count')}>
        <Figure value={big} />
      </Title>
      <Stack gap={0}>
        <Text kind="strong">{small}</Text>
      </Stack>
    </Group>
  );
}

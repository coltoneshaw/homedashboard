import { Box, Group, Stack } from '@mantine/core';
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
  What it is a number of: "of 20 books", "of the way". Empty draws nothing beside the number.
  */
  small: string;
  /**
  Put the small label under the big words, and size the words to fit a narrow tile.
  For words ("Less than 1%") rather than a number.
  */
  stacked?: boolean;
  /**
  `beside` puts the word on the number's baseline, never wrapping, as a Money
  tile reads: "71% used".
  */
  layout?: 'inline' | 'beside';
  /**
  `beside` only: a smaller number, for a tile short on room. With
  `isDisplay`, the display number one size down.
  */
  isCompact?: boolean;
  /**
  `beside` only: a larger number, for a glance tile read from across the room.
  */
  isDisplay?: boolean;
}

/**
A goal as one big number, for a goal that only needs a glance. The number
is a `Figure`, so it hides with the rest of the screen's numbers.
*/
export function BigNumber({
  big,
  small,
  stacked,
  layout = 'inline',
  isCompact = false,
  isDisplay = false,
}: BigNumberProperties) {
  if (layout === 'beside' && !stacked) {
    return (
      <Group gap="sm" align="baseline" wrap="nowrap" data-layout="beside">
        <Box className={pick(classes, 'beside')} mod={{ compact: isCompact, display: isDisplay }}>
          <Figure value={big} />
        </Box>
        {small === '' ? null : (
          <Text kind="strong" size={isDisplay ? 'lg' : 'md'}>
            {small}
          </Text>
        )}
      </Group>
    );
  }
  if (stacked) {
    return (
      <Stack gap="xs" miw={0} className={pick(classes, 'wordsBox')} data-layout="stacked">
        <Title
          order={1}
          phone="bigNumber"
          className={`${pick(classes, 'words')} ${pick(classes, 'wordsFit')}`}
        >
          {big}
        </Title>
        <Text kind="strong">{small}</Text>
      </Stack>
    );
  }
  return (
    <Group gap="md" style={{ rowGap: 0 }} align="center" wrap="wrap" data-layout="inline">
      <Title order={1} isHeading={false} phone="bigNumber" className={pick(classes, 'count')}>
        <Figure value={big} />
      </Title>
      {small === '' ? null : (
        <Stack gap={0}>
          <Text kind="strong" data-grows="words">
            {small}
          </Text>
        </Stack>
      )}
    </Group>
  );
}

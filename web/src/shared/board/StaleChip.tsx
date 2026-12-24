import { IconCloudOff } from '@tabler/icons-react';
import { clockIn } from '@/lib/dates';
import { useStaleFor } from '@/lib/useStale';
import { Badge, Icon, pick, Text } from '@/shared/ds';
import classes from './StaleChip.module.css';
import { useNow } from './useNow';

/**
The pill in the header row that says the wall is out of date, and since when:
"Out of date since 4:12 PM", in the household's clock. Nothing while the wall
is in step, and nothing for the first minute it is not. On a phone it is only
its icon, and the words are its label.
*/
export function StaleChip() {
  const length = useStaleFor();
  const now = useNow();
  if (length === undefined) return null;
  const since = clockIn(new Date(now.at - length), now.timezone);
  const words = `Out of date since ${since.time} ${since.period.toUpperCase()}`;
  return (
    <Badge
      tone="attention"
      size="lg"
      className={pick(classes, 'chip')}
      role="status"
      aria-label={words}
      leftSection={<Icon of={IconCloudOff} size="xs" />}
    >
      <Text span inherit visibleFrom="sm">
        {words}
      </Text>
    </Badge>
  );
}

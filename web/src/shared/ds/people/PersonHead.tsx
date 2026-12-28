import { Box, Group, Progress, Stack } from '@mantine/core';
import { PersonAvatar } from './PersonAvatar';

interface PersonHeadProperties {
  name: string;
  color: string;
  /**
  What the list is: "Fi's jobs".
  */
  title: string;
  /**
  How many of today's are left, and of how many.
  */
  left: number;
  total: number;
  /**
  Their stars this week, when the list earns stars.
  */
  stars?: number | undefined;
}

function leftLine(left: number, total: number): string {
  if (total === 0) return 'Nothing today';
  if (left === 0) return 'All done today';
  return `${left} of ${total} left today`;
}

/**
The head of a person's own list: their big face, the list's name, what is left
today and a bar of how far the day has come.
*/
export function PersonHead({ name, color, title, left, total, stars }: PersonHeadProperties) {
  const done = total - left;
  return (
    <Group gap="md" wrap="nowrap" align="center">
      <PersonAvatar name={name} color={color} size="xl" />
      <Stack gap="xs" flex={1} miw={0}>
        <span>{title}</span>
        <Group gap="md" wrap="nowrap" justify="space-between">
          <Box component="span" fz="md" fw={700}>
            {leftLine(left, total)}
          </Box>
          {stars === undefined ? null : (
            <Box component="span" fz="md" fw={700}>{`${stars} ★ this week`}</Box>
          )}
        </Group>
        {total > 0 ? (
          <Progress
            size="lg"
            radius="xl"
            value={(done / total) * 100}
            color="var(--wall-on-fill)"
            bg="color-mix(in srgb, var(--wall-on-fill) 20%, transparent)"
            aria-label={`${done} of ${total} done today`}
          />
        ) : null}
      </Stack>
    </Group>
  );
}

import { Progress, Stack } from '@mantine/core';
import { Text, Tile, Title } from '@/shared/ds';

/**
The gallery's drawing of Jobs this week: made-up numbers, no family data.
*/
export function WeekPreview() {
  return (
    <Tile label="Jobs this week">
      <Stack gap="sm">
        <Title order={1} isHeading={false}>
          7 of 9
        </Title>
        <Text kind="strong">done so far</Text>
        <Progress size="sm" value={78} aria-label="7 of 9 jobs done" />
      </Stack>
    </Tile>
  );
}

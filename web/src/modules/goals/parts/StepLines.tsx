import { Group, Stack } from '@mantine/core';
import { IconCircle, IconCircleCheck } from '@tabler/icons-react';
import type { GoalStep } from '@/lib/wire';
import { Icon, MoreLine, Text } from '@/shared/ds';

/**
A checklist's steps, done ones ticked, as many as the tile has room for and how many are left out.
*/
export function StepLines({ steps, most }: { steps: readonly GoalStep[]; most: number }) {
  // What is still to do comes first; the standing line says how many are done.
  const ordered = steps.toSorted((a, b) => Number(a.isDone) - Number(b.isDone));
  // The "+N more" line takes one of the rows. A tile of one row has no room for it and shows the next step only.
  const hasMore = ordered.length > most && most > 1;
  const shown = ordered.slice(0, hasMore ? most - 1 : most);
  return (
    <Stack gap="xs" role="list" aria-label="Steps" miw={0}>
      {shown.map((step) => (
        <Group key={step.id} gap="sm" wrap="nowrap" role="listitem" miw={0}>
          <Icon
            of={step.isDone ? IconCircleCheck : IconCircle}
            tone={step.isDone ? 'active' : 'quiet'}
            label={step.isDone ? 'Done' : 'To do'}
          />
          <Text lineClamp={1} miw={0} flex="1 1 0">
            {step.title}
          </Text>
        </Group>
      ))}
      {hasMore ? <MoreLine count={ordered.length - shown.length} /> : null}
    </Stack>
  );
}

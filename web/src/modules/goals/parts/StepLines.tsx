import { Group } from '@mantine/core';
import { IconCircle, IconCircleCheck, IconLock } from '@tabler/icons-react';
import type { GoalStep } from '@/lib/wire';
import { FitList, Icon, Text } from '@/shared/ds';

/**
A checklist's steps, what is still to do first and done ones ticked: as many
as the room has whole (FitList), then "+N more", which opens the goal. A gate
step, which only a parent ticks and the server leaves out of "N of M steps",
carries a small lock so the listed steps and the count read right together.
*/
export function StepLines({ steps, onMore }: { steps: readonly GoalStep[]; onMore?: () => void }) {
  // What is still to do comes first; the standing line says how many are done.
  const ordered = steps.toSorted((a, b) => Number(a.isDone) - Number(b.isDone));
  return (
    <FitList
      label="Steps"
      noun="steps"
      items={ordered}
      keyOf={(step) => String(step.id)}
      signature={ordered.map((step) => (step.isDone ? 'd' : '')).join(',')}
      {...(onMore ? { onMore } : {})}
    >
      {(step) => (
        <Group gap="sm" wrap="nowrap" miw={0}>
          <Icon
            of={step.isDone ? IconCircleCheck : IconCircle}
            tone={step.isDone ? 'active' : 'quiet'}
            label={step.isDone ? 'Done' : 'To do'}
          />
          <Text miw={0} flex="0 1 auto">
            {step.title}
          </Text>
          {step.isGate ? (
            <Icon of={IconLock} tone="quiet" label="Only a parent ticks this" />
          ) : null}
        </Group>
      )}
    </FitList>
  );
}

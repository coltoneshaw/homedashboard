import { Box, Group, Stack } from '@mantine/core';
import { IconCircle, IconCircleCheck, IconLock } from '@tabler/icons-react';
import type { GoalStep } from '@/lib/wire';
import { Icon, IconButton, Text } from '@/shared/ds';

interface SheetStepsProperties {
  steps: readonly GoalStep[];
  /**
  Ticks a step. Called for a step this reader is offered a tick on; left out, there are none.
  */
  onTick?: (step: GoalStep) => void;
  /**
  Whether a gate step is offered a tick too (a parent, or a wall a parent's PIN can step in at).
  */
  isGateTickable?: boolean;
  isBusy?: boolean;
}

/**
Every step of a checklist, whole, in the goal's sheet: what is still to do
first, then what is done, then the steps only a parent ticks, apart and last
with their lock. The server leaves those out of "N of M steps", so they are
set apart rather than mixed into the count. The sheet scrolls when the list is long.
*/
export function SheetSteps({
  steps,
  onTick,
  isGateTickable = false,
  isBusy = false,
}: SheetStepsProperties) {
  const ordinary = steps.filter((step) => !step.isGate);
  const gates = steps.filter((step) => step.isGate);
  const ordered = [...ordinary.filter((s) => !s.isDone), ...ordinary.filter((s) => s.isDone)];
  const row = (step: GoalStep) => (
    <li key={step.id}>
      <Group gap="sm" wrap="nowrap" miw={0}>
        {!onTick || step.isDone || (!isGateTickable && step.isGate) ? (
          <Box
            w="var(--wall-touch)"
            h="var(--wall-touch)"
            style={{ display: 'grid', placeItems: 'center', flex: 'none' }}
          >
            <Icon
              of={step.isDone ? IconCircleCheck : IconCircle}
              tone={step.isDone ? 'active' : 'quiet'}
              label={step.isDone ? 'Done' : 'To do'}
            />
          </Box>
        ) : (
          <IconButton
            icon={IconCircle}
            kind="ghost"
            isTouchSized
            label={`Tick ${step.title}`}
            disabled={isBusy}
            onClick={() => {
              onTick(step);
            }}
          />
        )}
        <Text miw={0} flex="0 1 auto">
          {step.title}
        </Text>
        {step.isGate ? <Icon of={IconLock} tone="quiet" label="Only a parent ticks this" /> : null}
      </Group>
    </li>
  );
  return (
    <Stack gap="sm">
      <Stack component="ul" gap="xs" aria-label="Steps" p={0} m={0} style={{ listStyle: 'none' }}>
        {ordered.map((step) => row(step))}
      </Stack>
      {gates.length > 0 ? (
        <Stack gap="xs">
          <Text size="sm" tone="quiet">
            Parent steps, not in the count
          </Text>
          <Stack
            component="ul"
            gap="xs"
            aria-label="Parent steps"
            p={0}
            m={0}
            style={{ listStyle: 'none' }}
          >
            {gates.map((step) => row(step))}
          </Stack>
        </Stack>
      ) : null}
    </Stack>
  );
}

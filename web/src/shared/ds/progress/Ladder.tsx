import { Box } from '@mantine/core';
import { IconCheck, IconPointFilled } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './Ladder.module.css';

interface LadderStep {
  /**
  What is written under the step: "Wk 3" or "8 mi".
  */
  label: string;
  /**
  How tall the step is next to the others, in any unit.
  */
  height: number;
  state: 'done' | 'now' | 'open';
}

interface LadderProperties {
  steps: readonly LadderStep[];
  /**
  What the ladder builds to, for screen readers: "Half marathon training".
  */
  label: string;
  color?: string;
  /**
  How many steps to draw, around the one that is `now`. The rest are counted
  for screen readers and not drawn. Twelve by default.
  */
  window?: number;
}

/**
The first step to draw: the window is centered on the current step, and kept
inside the ladder at both ends.
*/
function windowStart(steps: readonly LadderStep[], size: number): number {
  if (steps.length <= size) return 0;
  const now = steps.findIndex((step) => step.state === 'now');
  const current = now === -1 ? steps.filter((step) => step.state === 'done').length : now;
  return Math.max(0, Math.min(current - Math.floor(size / 2), steps.length - size));
}

/**
Steps that climb to a finish, for "follow a plan" goals: the weeks of a
training plan, or the stages of learning to ride a bike. A long ladder draws
a window of steps around the current one.
*/
export function Ladder({ steps, label, color, window: size = 12 }: LadderProperties) {
  const tallest = Math.max(...steps.map((step) => step.height), 1);
  const done = steps.filter((step) => step.state === 'done').length;
  const first = windowStart(steps, size);
  const shown = steps.slice(first, first + size);
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={`${label}: step ${String(Math.min(done + 1, steps.length))} of ${String(steps.length)}`}
      __vars={color ? { '--ladder-fill': color } : {}}
    >
      {shown.map((step, index) => (
        // Steps have no identity but their position.
        <Box key={first + index} className={pick(classes, 'step')}>
          <Box
            className={pick(classes, 'bar')}
            data-state={step.state}
            __vars={{ '--ladder-height': `${(step.height / tallest) * 100}%` }}
          />
          {/* Done and now carry a mark as well as a color, so a pale person color still tells them from open. */}
          <Box className={pick(classes, 'mark')}>
            {step.state === 'open' ? null : (
              <Icon of={step.state === 'done' ? IconCheck : IconPointFilled} size="xs" />
            )}
          </Box>
          <Text
            size="xs"
            kind="strong"
            ta="center"
            {...(step.state === 'open' ? { c: 'dimmed' } : {})}
          >
            {step.label}
          </Text>
        </Box>
      ))}
    </Box>
  );
}

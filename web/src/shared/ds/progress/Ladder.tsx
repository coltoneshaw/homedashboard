import { Box } from '@mantine/core';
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
}

/**
Steps that climb to a finish, for "follow a plan" goals: the weeks of a
training plan, or the stages of learning to ride a bike.
*/
export function Ladder({ steps, label, color }: LadderProperties) {
  const tallest = Math.max(...steps.map((step) => step.height), 1);
  const done = steps.filter((step) => step.state === 'done').length;
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={`${label}: step ${Math.min(done + 1, steps.length)} of ${steps.length}`}
      __vars={color ? { '--ladder-fill': color } : {}}
    >
      {steps.map((step, index) => (
        // Steps have no identity but their position.
        <Box key={index} className={pick(classes, 'step')}>
          <Box
            className={pick(classes, 'bar')}
            data-state={step.state}
            __vars={{ '--ladder-height': `${(step.height / tallest) * 100}%` }}
          />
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

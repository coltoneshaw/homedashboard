import { Box } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { Figure } from '../base/Figure';
import { Icon } from '../base/Icon';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './StepList.module.css';

interface Step {
  /**
  What identifies the row between renders.
  */
  id: string | number;
  /**
  What the step is: "Book the venue".
  */
  label: string;
  /**
  done: finished. next: the one to do now. open: still to come.
  */
  state: 'done' | 'next' | 'open';
  /**
  A small line under the label: "by Sat, Dec 20".
  */
  note?: string;
}

interface StepListProperties {
  steps: readonly Step[];
  /**
  What the steps lead to, for screen readers: "Plan the party".
  */
  label: string;
  /**
  How many steps that are not done to draw; the rest are counted as "and N
  more". Every finished step is always drawn.
  */
  limit?: number;
}

const STATE_WORDS = { done: 'Done', next: 'Next', open: 'To do' } as const;

/**
Steps in order, with the ones that are finished marked off and the next one
stood out. It only shows: a control to tick a step is something the caller
puts in a row, not part of this list.
*/
export function StepList({ steps, label, limit = 5 }: StepListProperties) {
  const open = steps.filter((step) => step.state !== 'done');
  const shownOpen = new Set(open.slice(0, limit).map((step) => step.id));
  const shown = steps.filter((step) => step.state === 'done' || shownOpen.has(step.id));
  const more = open.length - shownOpen.size;
  return (
    <Box className={pick(classes, 'root')}>
      <Box component="ol" className={pick(classes, 'list')} aria-label={label}>
        {shown.map((step) => (
          <Box
            component="li"
            key={step.id}
            className={pick(classes, 'row')}
            data-state={step.state}
          >
            <Box className={pick(classes, 'box')} role="img" aria-label={STATE_WORDS[step.state]}>
              {step.state === 'done' ? <Icon of={IconCheck} /> : null}
            </Box>
            <Box className={pick(classes, 'words')}>
              <Text kind={step.state === 'next' ? 'strong' : 'body'}>{step.label}</Text>
              {step.note === undefined ? null : (
                <Text size="sm" tone="quiet">
                  {step.note}
                </Text>
              )}
            </Box>
          </Box>
        ))}
      </Box>
      {more > 0 ? (
        <Text size="sm" tone="quiet">
          and <Figure value={String(more)} /> more
        </Text>
      ) : null}
    </Box>
  );
}

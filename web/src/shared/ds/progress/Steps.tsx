import { VisuallyHidden } from '@mantine/core';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './Steps.module.css';

interface StepsProperties {
  /**
  The name of each step, in order.
  */
  labels: readonly string[];
  /**
  The step showing, from 0.
  */
  at: number;
}

/**
Where someone is in a short flow: a bar a step, the ones done and the one
showing filled. Wide, each bar has its name under it; narrow, only "Step 2 of
5". It is read out as "Step 2 of 5, Household" and is not a tab list: the
steps are not pressed.
*/
export function Steps({ labels, at }: StepsProperties) {
  const spoken = `Step ${String(at + 1)} of ${String(labels.length)}`;
  return (
    <div className={pick(classes, 'root')}>
      <VisuallyHidden>{`${spoken}, ${labels[at] ?? ''}`}</VisuallyHidden>
      <ol className={pick(classes, 'list')} aria-hidden="true">
        {labels.map((label, index) => (
          <li
            key={label}
            className={pick(classes, 'step')}
            data-done={index < at || undefined}
            data-now={index === at || undefined}
          >
            <span className={pick(classes, 'bar')} />
            <span className={pick(classes, 'label')}>
              <Text kind={index === at ? 'strong' : 'body'} tone={index === at ? 'plain' : 'quiet'}>
                {label}
              </Text>
            </span>
          </li>
        ))}
      </ol>
      <span className={pick(classes, 'short')} aria-hidden="true">
        <Text tone="quiet">{spoken}</Text>
      </span>
    </div>
  );
}

import { Checkbox, Group, Stack } from '@mantine/core';
import { use } from 'react';
import type { ReactNode } from 'react';
import { IconLock } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { IsRowShort } from '../lists/inListItem';
import scale from '../layout/tileType.module.css';
import classes from './TickRow.module.css';

interface TickRowProperties {
  label: string;
  /**
  A second, smaller line: when it is due or who helps.
  */
  detail?: string;
  /**
  The second line needs attention (it is late), so it is drawn in coral.
  */
  isDetailUrgent?: boolean;
  isDone: boolean;
  onChange: (isDone: boolean) => void;
  /**
  lg is the big row on a personal dashboard; md is everywhere else.
  */
  size?: 'md' | 'lg';
  /**
  Fills the tick with a person's color instead of the default.
  */
  color?: string;
  /**
  Something at the far end of the row, such as a pill.
  */
  aside?: ReactNode;
  /**
  The tick means "include this", not "done": a ticked row is drawn as it is, not struck through, and the row is as tall as a wall touch.
  */
  isChoice?: boolean;
  /**
  The row is not this reader's to tick: it is drawn quiet with a small lock, cannot be pressed, and is still read. `lockedNote` says why ("Fi's job") and is part of its name.
  */
  isLocked?: boolean;
  lockedNote?: string;
}

/**
One thing to do. The whole row is the touch target; done is struck through.
*/
export function TickRow({
  label,
  detail,
  isDetailUrgent = false,
  isDone,
  onChange,
  size = 'md',
  color,
  aside,
  isChoice = false,
  isLocked = false,
  lockedNote,
}: TickRowProperties) {
  const isShort = use(IsRowShort);
  return (
    <Checkbox.Card
      className={pick(classes, 'row')}
      checked={isDone}
      onChange={isLocked ? () => undefined : onChange}
      data-size={size}
      {...(isLocked && { 'data-locked': true, 'aria-disabled': true, tabIndex: -1 })}
      {...(isLocked && lockedNote && { 'aria-label': `${label}, ${lockedNote}` })}
      {...(isChoice ? { 'data-choice': true } : {})}
    >
      {/* The tick sits on the label's first line, however many lines it wraps to. */}
      <Group wrap="nowrap" align="flex-start" gap={size === 'lg' ? 'lg' : 'sm'}>
        <Checkbox.Indicator size={size} {...(color ? { color } : {})} />
        <Stack gap={0} flex={1}>
          <Text
            className={`${pick(classes, 'label')} ${pick(scale, 'rowName')}`}
            size={size === 'lg' ? 'xl' : 'md'}
            kind="strong"
            mod={{ short: isShort }}
            {...(isShort && { title: label })}
          >
            {label}
          </Text>
          {/* A row shortened to fit a short tile keeps its label and what is beside it, not its detail. */}
          {detail && !isShort ? (
            <Text size="sm" {...(isDetailUrgent ? { c: 'coral.7', fw: 700 } : { c: 'dimmed' })}>
              {detail}
            </Text>
          ) : null}
        </Stack>
        {isLocked ? <Icon of={IconLock} size="sm" tone="quiet" /> : null}
        {aside}
      </Group>
    </Checkbox.Card>
  );
}

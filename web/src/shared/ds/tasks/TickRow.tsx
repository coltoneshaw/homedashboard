import { Box, Checkbox, Group, Stack, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { use } from 'react';
import type { ReactNode } from 'react';
import { IconLock } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { ReadWords } from '../base/Reading';
import { isReadable, useReading } from '../base/readingContext';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { IsRowShort } from '../lists/inListItem';
import scale from '../layout/tileType.module.css';
import tickCard from '../theme/components/TickCard.module.css';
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
  /**
  The second line is left off the screen to fit a dense list, and is still read by a screen reader.
  */
  isDetailHidden?: boolean;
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
  A control of its own at the far end, inside the row's box and outside its press, such as a pencil that opens the thing. The row keeps its width; its words make room.
  */
  action?: ReactNode;
  /**
  The tick means "include this", not "done": a ticked row is drawn as it is, not struck through, and the row is as tall as a wall touch.
  */
  isChoice?: boolean;
  /**
  The row is not this reader's to tick: it is drawn quiet with a small lock, cannot be pressed, and is still read. `lockedNote` says why ("Fi's job") and is part of its name.
  */
  isLocked?: boolean;
  lockedNote?: string;
  /**
  What reading mode says for this row, in plain words ("Feed the dogs, not done"). Left out, no speaker.
  */
  says?: string;
}

/**
One thing to do. The whole row is the touch target; done is struck through. An `action` sits inside the row at its far end.
*/
export function TickRow(properties: TickRowProperties) {
  const { action } = properties;
  if (action === undefined) return <TickRowBody {...properties} />;
  return (
    <Box className={pick(classes, 'withAction')}>
      <TickRowBody {...properties} />
      <Box className={pick(classes, 'action')}>{action}</Box>
    </Box>
  );
}

/**
The row itself: the tick, the words and what is beside them.
*/
function TickRowBody({
  label,
  detail,
  isDetailUrgent = false,
  isDetailHidden = false,
  isDone,
  onChange,
  size = 'md',
  color,
  aside,
  isChoice = false,
  isLocked = false,
  lockedNote,
  says,
}: TickRowProperties) {
  const isShort = use(IsRowShort);
  // What is beside the words (a stars chip) takes no height of its own, so a row with one is as tall as a row without.
  const asideBox = aside ? <span className={pick(classes, 'aside')}>{aside}</span> : null;
  const reading = useReading();
  const named = (words: ReactNode) => (
    <Text
      className={`${pick(classes, 'label')} ${pick(scale, 'rowName')}`}
      size={size === 'lg' ? 'xl' : 'md'}
      kind="strong"
      mod={{ short: isShort }}
      {...(isShort && { title: label })}
    >
      {words}
    </Text>
  );
  // A row shortened to fit a short tile keeps its label and what is beside it, not its detail.
  const detailText = detail && !isShort ? detail : null;
  const shownLine = detailText ? (
    <Text
      size="sm"
      {...(!isDetailUrgent && { className: pick(classes, 'detail') })}
      {...(isDetailUrgent ? { c: 'coral.7', fw: 700 } : { c: 'dimmed' })}
    >
      {detailText}
    </Text>
  ) : null;
  const detailLine =
    detailText && isDetailHidden ? <VisuallyHidden>{detailText}</VisuallyHidden> : shownLine;
  if (isReadable(reading, says)) {
    // Read is on: the row is not one big button. The tick circle ticks, the words read, and the row
    // is drawn exactly as it was, so nothing moves.
    return (
      <Box
        role="group"
        aria-label={label}
        className={`${pick(tickCard, 'card')} ${pick(classes, 'row')} ${pick(classes, 'readRow')}`}
        {...(isDone && { 'data-checked': true })}
        data-size={size}
        {...(isLocked && { 'data-locked': true })}
        {...(isChoice ? { 'data-choice': true } : {})}
      >
        <Group
          wrap="nowrap"
          align="center"
          gap={size === 'lg' ? 'lg' : 'sm'}
          className={pick(classes, 'inner')}
        >
          <UnstyledButton
            role="checkbox"
            aria-checked={isDone}
            aria-label={label}
            disabled={isLocked}
            onClick={() => {
              onChange(!isDone);
            }}
          >
            <Checkbox.Indicator size={size} checked={isDone} {...(color ? { color } : {})} />
          </UnstyledButton>
          <Stack gap={0} className={pick(classes, 'words')}>
            {named(
              <ReadWords says={says} name={label}>
                {label}
              </ReadWords>,
            )}
            {detailLine}
          </Stack>
          {isLocked ? <Icon of={IconLock} size="sm" tone="quiet" /> : null}
          {asideBox}
        </Group>
      </Box>
    );
  }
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
      {/* The tick and the words are centered up and down in the row, however many lines they take. */}
      <Group
        wrap="nowrap"
        align="center"
        gap={size === 'lg' ? 'lg' : 'sm'}
        className={pick(classes, 'inner')}
      >
        <Checkbox.Indicator size={size} {...(color ? { color } : {})} />
        <Stack gap={0} className={pick(classes, 'words')}>
          {named(label)}
          {detailLine}
        </Stack>
        {isLocked ? <Icon of={IconLock} size="sm" tone="quiet" /> : null}
        {asideBox}
      </Group>
    </Checkbox.Card>
  );
}

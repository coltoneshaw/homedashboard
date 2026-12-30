import { Box, Checkbox, Group, Stack, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { use, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { IconLock } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { useBoxWidth } from '../base/useBoxWidth';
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
  /**
  The name keeps to one line and ends in an ellipsis, so every row of a list tile is one height. The whole name is its title.
  */
  isOneLine?: boolean;
  /**
  The name keeps to two lines and ends in an ellipsis; the whole name is its title. For a tile's rows that are not one line.
  */
  isTwoLines?: boolean;
  /**
  What is beside the words sits under the name whatever the name's length, so every row of a narrow list is laid out alike.
  */
  isAsideUnder?: boolean;
}

/**
What is beside the words (a store pill) moves under the name when the name would pass two lines
beside it, so the name has the row's width. It is decided at the row's width and kept until the
row grows wider, so the move never flips back and forth.
*/
function useAsideDrops(isOn: boolean, label: string) {
  const words = useRef<HTMLDivElement | null>(null);
  const { ref: row, width } = useBoxWidth();
  const [droppedAt, setDroppedAt] = useState(0);
  const isDropped = isOn && droppedAt > 0 && width <= droppedAt;
  useLayoutEffect(() => {
    const name = words.current?.firstElementChild;
    if (!isOn || isDropped || width === 0 || !(name instanceof HTMLElement)) return;
    const line = Number(getComputedStyle(name).lineHeight.replace('px', ''));
    // A name kept to two lines still has its whole height to scroll.
    const tall = Math.max(name.getBoundingClientRect().height, name.scrollHeight);
    if (line > 0 && tall > line * 2.5) setDroppedAt(width);
  }, [isOn, isDropped, width, label]);
  return { row, words, isDropped };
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
  isOneLine = false,
  isTwoLines = false,
  isAsideUnder = false,
}: TickRowProperties) {
  const isShort = use(IsRowShort);
  const hasAside = aside !== undefined && !isShort;
  const {
    row: rowBox,
    words: wordsBox,
    isDropped: isMeasuredDown,
  } = useAsideDrops(hasAside && !isOneLine && !isAsideUnder, label);
  const isDropped = isMeasuredDown || (hasAside && isAsideUnder);
  // What is beside the words (a stars chip) takes no height of its own, so a row with one is as tall as a row without.
  const asideBox = aside ? <span className={pick(classes, 'aside')}>{aside}</span> : null;
  const reading = useReading();
  const named = (words: ReactNode) => (
    <Text
      className={`${pick(classes, 'label')} ${pick(scale, 'rowName')}`}
      size={size === 'lg' ? 'xl' : 'md'}
      kind="strong"
      mod={{ short: isShort || isTwoLines, 'one-line': isOneLine }}
      {...((isShort || isOneLine || isTwoLines) && { title: label })}
    >
      {words}
    </Text>
  );
  // A row shortened to fit a short tile keeps its label and what is beside it, not its detail.
  const detailText = detail && !isShort && !isOneLine ? detail : null;
  const shownLine = detailText ? (
    <Text
      size="sm"
      {...(!isDetailUrgent && { className: pick(classes, 'detail') })}
      {...(isDetailUrgent ? { c: 'coral.7', fw: 700 } : { c: 'dimmed' })}
    >
      {detailText}
    </Text>
  ) : null;
  const hiddenOrShown =
    detailText && isDetailHidden ? <VisuallyHidden>{detailText}</VisuallyHidden> : shownLine;
  const detailLine =
    asideBox && isDropped ? (
      <Group gap="xs" wrap="nowrap" className={pick(classes, 'under')}>
        {asideBox}
        {hiddenOrShown}
      </Group>
    ) : (
      hiddenOrShown
    );
  const besideBox = isDropped ? null : asideBox;
  // A one-line row keeps its amount or note on the name's line, quiet, shortened before the name is.
  const oneLineDetail =
    isOneLine && detail && !isShort && !isDetailHidden ? (
      <Text
        size="sm"
        className={pick(classes, 'lineDetail')}
        {...(isDetailUrgent ? { c: 'coral.7', fw: 700 } : { c: 'dimmed' })}
      >
        {detail}
      </Text>
    ) : null;
  const nameLine = (name: ReactNode) =>
    oneLineDetail ? (
      <Box className={pick(classes, 'line')}>
        {name}
        {oneLineDetail}
      </Box>
    ) : (
      name
    );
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
          ref={rowBox}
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
          <Stack ref={wordsBox} gap={0} className={pick(classes, 'words')}>
            {nameLine(
              named(
                <ReadWords says={says} name={label}>
                  {label}
                </ReadWords>,
              ),
            )}
            {detailLine}
          </Stack>
          {isLocked ? <Icon of={IconLock} size="sm" tone="quiet" /> : null}
          {besideBox}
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
        ref={rowBox}
        wrap="nowrap"
        align="center"
        gap={size === 'lg' ? 'lg' : 'sm'}
        className={pick(classes, 'inner')}
      >
        <Checkbox.Indicator size={size} {...(color ? { color } : {})} />
        <Stack ref={wordsBox} gap={0} className={pick(classes, 'words')}>
          {nameLine(named(label))}
          {detailLine}
        </Stack>
        {isLocked ? <Icon of={IconLock} size="sm" tone="quiet" /> : null}
        {besideBox}
      </Group>
    </Checkbox.Card>
  );
}

import { UnstyledButton } from '@mantine/core';
import {
  IconCalendarEvent,
  IconClipboardList,
  IconPlane,
  IconStar,
  IconTarget,
} from '@tabler/icons-react';
import { use } from 'react';
import { Icon } from '../base/Icon';
import { ReadWords } from '../base/Reading';
import { isReadable, useReading } from '../base/readingContext';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { IsRowShort } from '../lists/inListItem';
import { PersonDots } from '../people/PersonDots';
import classes from './EventLine.module.css';

/**
What kind of date that matters a line is, which picks its icon: a special
date (a birthday, a holiday), someone traveling, a project's day, a goal's
night, or any other all-day event.
*/
export type DateKind = 'special' | 'travel' | 'project' | 'goal' | 'allDay';

/**
The icon of each kind of date that matters, one table for every list that draws one.
*/
export const datePictures = {
  special: IconStar,
  travel: IconPlane,
  project: IconClipboardList,
  goal: IconTarget,
  allDay: IconCalendarEvent,
} as const;

/**
One thing on a calendar day, as the week and the month write it.
*/
export interface DayLine {
  id: string;
  text: string;
  /**
  One color per person it is for. Empty for the whole family: one yellow dot.
  */
  colors: readonly string[];
  /**
  A date that matters: drawn in the pale band at the top of its day, with its icon.
  */
  kind?: DateKind;
  /**
  Who it is for when it is on two calendars: "Alex + Jo", in plain text after the title.
  */
  names?: string;
}

interface EventLineProperties {
  line: DayLine;
  /**
  md in a list, sm in the week, xs in a month's narrow day.
  */
  size: 'xs' | 'sm' | 'md';
  /**
  A date that matters without its band: its icon and name alone, in a list of dates.
  */
  isBare?: boolean;
  /**
  Keeps the words to one line, cut with dots (the month's narrow day). Left
  out, they wrap.
  */
  isOneLine?: boolean;
  /**
  Room to be a touch tall when pressed: in a list that has the room (the
  opened week, a day's popover), not in a tile that is counting its lines.
  */
  isTall?: boolean;
  onPick?: (id: string) => void;
}

/**
A plain line: a dot for each person and the words, no box around it. A date
that matters is a pale band with its icon and the words in bold.
*/
export function EventLine({
  line,
  size,
  isOneLine = false,
  isBare = false,
  isTall = false,
  onPick,
}: EventLineProperties) {
  const reading = useReading();
  // The only row a list has room for, shortened: its words on one line, no names.
  const isShort = use(IsRowShort);
  const isOne = isOneLine || isShort;
  const words = (
    <span className={pick(classes, 'words')}>
      <Text
        size={size}
        kind={line.kind ? 'strong' : 'body'}
        lh="xs"
        className={pick(classes, isOne ? 'oneLine' : 'wrap')}
        {...(isShort && { title: line.text })}
      >
        <ReadWords says={line.text} name={line.text}>
          {line.text}
        </ReadWords>
      </Text>
      {isShort || line.names === undefined ? null : (
        <Text size="xs" tone="quiet" lh="xs" className={pick(classes, 'wrap')}>
          {line.names}
        </Text>
      )}
    </span>
  );
  const body = (
    <>
      {line.kind ? (
        <Icon of={datePictures[line.kind]} size="sm" className={pick(classes, 'mark')} />
      ) : (
        <span className={pick(classes, 'mark')}>
          <PersonDots colors={line.colors} />
        </span>
      )}
      {words}
    </>
  );
  const look = {
    className: pick(classes, 'line'),
    'data-date': isBare || line.kind === undefined ? undefined : true,
    'data-size': size,
  };
  const press = { ...look, 'data-press': true, 'data-tall': isTall || undefined };
  // Read on: the title reads, so the line is not also a button that opens the event.
  return onPick && !isReadable(reading, line.text) ? (
    <UnstyledButton
      {...press}
      onClick={() => {
        onPick(line.id);
      }}
    >
      {body}
    </UnstyledButton>
  ) : (
    <div {...look}>{body}</div>
  );
}

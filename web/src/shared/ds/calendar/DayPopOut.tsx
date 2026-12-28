import { Stack, UnstyledButton } from '@mantine/core';
import { IconPlus } from '@tabler/icons-react';
import { longDay } from '@/lib/dates';
import { Button } from '../base/Button';
import { Dialog } from '../base/Dialog';
import { Icon } from '../base/Icon';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { PersonDots } from '../people/PersonDots';
import { EventLine } from './EventLine';
import type { DayLine } from './EventLine';
import classes from './DayPopOut.module.css';

/**
One thing on the opened day: a date that matters, or an event with its time.
*/
export interface DayPopOutLine extends DayLine {
  /**
  "9:30". Left out for an all-day event.
  */
  time?: string;
}

interface DayPopOutProperties {
  /**
  The day open, as YYYY-MM-DD. Left out, the pop-out is closed.
  */
  day?: string;
  lines: readonly DayPopOutLine[];
  onClose: () => void;
  /**
  Called with a line's id when it is pressed: opening the event.
  */
  onPick?: (id: string) => void;
  /**
  Adds an event on the day. Left out for anyone who cannot add.
  */
  onAdd?: (day: string) => void;
}

/**
One event: its time, its people's dots and its title, all one press.
*/
function Row({ line, onPick }: { line: DayPopOutLine; onPick?: (id: string) => void }) {
  const body = (
    <>
      <Text kind="strong" tone="quiet" className={pick(classes, 'time')}>
        {line.time ?? 'All day'}
      </Text>
      <PersonDots colors={line.colors} />
      <span className={pick(classes, 'words')}>
        <Text kind="strong">{line.text}</Text>
        {line.names === undefined ? null : (
          <Text size="sm" tone="quiet">
            {line.names}
          </Text>
        )}
      </span>
    </>
  );
  return onPick ? (
    <UnstyledButton
      className={pick(classes, 'row')}
      onClick={() => {
        onPick(line.id);
      }}
    >
      {body}
    </UnstyledButton>
  ) : (
    <div className={pick(classes, 'row')}>{body}</div>
  );
}

/**
A day opened from a month, small and centered: its name on top, the dates
that matter, every event with its time and dots in tight rows, and Add event
for that day. It is as tall as its list. The frame is the design system's
Dialog for now, so a pop-out of its own can replace it here alone.
*/
export function DayPopOut({ day, lines, onClose, onPick, onAdd }: DayPopOutProperties) {
  const dates = lines.filter((line) => line.kind !== undefined);
  const events = lines.filter((line) => line.kind === undefined);
  return (
    <Dialog
      opened={day !== undefined}
      onClose={onClose}
      title={day === undefined ? '' : longDay(day)}
      size="sm"
      centered
    >
      {day === undefined ? null : (
        <Stack gap="sm">
          {dates.map((line) => (
            <EventLine key={line.id} line={line} size="md" isTall {...(onPick && { onPick })} />
          ))}
          {lines.length === 0 ? <Text tone="quiet">Nothing on</Text> : null}
          {events.length === 0 ? null : (
            <Stack gap={0}>
              {events.map((line) => (
                <Row key={line.id} line={line} {...(onPick && { onPick })} />
              ))}
            </Stack>
          )}
          {onAdd ? (
            <Button
              kind="soft"
              leftSection={<Icon of={IconPlus} size="sm" />}
              onClick={() => {
                onAdd(day);
              }}
            >
              Add event
            </Button>
          ) : null}
        </Stack>
      )}
    </Dialog>
  );
}

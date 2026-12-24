import { Box, Group } from '@mantine/core';
import type { ChoreItem } from '@/lib/wire';
import { Badge, pick, TickRow } from '@/shared/ds';
import classes from './JobRow.module.css';

interface JobRowProperties {
  job: ChoreItem;
  /**
  Called with what the tick should become.
  */
  onTick: (isDone: boolean) => void;
  /**
  The color of whoever the job is shown under.
  */
  color?: string;
  size?: 'md' | 'lg';
  /**
  A quiet line under the title: "This month, any day". A late job says "Late" instead.
  */
  detail?: string;
  /**
  Leaves the week's squares out, for a tile with no room for them.
  */
  isPlain?: boolean;
  /**
  Says an open row is not this reader's to tick, and why: "Fi's job". The server's `canTick` decides; the row is drawn locked. A done row is locked by the job's own `canUntick`, with this note or "Only a parent can undo".
  */
  lockedNote?: string | undefined;
}

/**
A daily job's seven days, Monday to Sunday: a filled square for each day it was done.
*/
function WeekSquares({ days }: { days: readonly boolean[] }) {
  return (
    <Group
      gap="xs"
      wrap="nowrap"
      role="img"
      aria-label={`${days.filter(Boolean).length} of 7 days done`}
    >
      {days.map((isDone, index) => (
        <Box
          key={index}
          w="xs"
          h="xs"
          bg={
            isDone ? 'var(--mantine-primary-color-filled)' : 'var(--mantine-color-default-border)'
          }
          bdrs="xs"
        />
      ))}
    </Group>
  );
}

/**
Why a done row is locked, if it is: the server's canUntick says whether this reader may take the tick back.
*/
function undoNote(job: ChoreItem, lockedNote: string | undefined): string | undefined {
  if (job.canUntick) return undefined;
  return lockedNote ?? 'Only a parent can undo';
}

/**
One job: its tick, its title, a daily job's week as squares, and its stars, yellow while the job is open.
*/
export function JobRow({
  job,
  onTick,
  color,
  size = 'md',
  detail,
  isPlain = false,
  lockedNote,
}: JobRowProperties) {
  const isLate = job.due === 'late' && !job.isDone;
  // A done row answers to its own canUntick alone; an open one to the person's canTick.
  const note = job.isDone ? undoNote(job, lockedNote) : lockedNote;
  return (
    <TickRow
      label={job.title}
      isDone={job.isDone}
      onChange={onTick}
      size={size}
      {...(note !== undefined && { isLocked: true, lockedNote: note })}
      {...(color ? { color } : {})}
      {...(isLate && { detail: 'Late', isDetailUrgent: true })}
      {...(!isLate && detail !== undefined && { detail })}
      aside={
        <Group gap="sm" wrap="nowrap">
          {!isPlain && job.weekDone ? (
            <Box className={pick(classes, 'squares')}>
              <WeekSquares days={job.weekDone} />
            </Box>
          ) : null}
          <Badge tone={job.isDone ? 'plain' : 'family'} size={size === 'lg' ? 'lg' : 'md'}>
            {`${job.stars} ★`}
          </Badge>
        </Group>
      }
    />
  );
}

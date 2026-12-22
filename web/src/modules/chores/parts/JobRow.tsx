import { Box, Group } from '@mantine/core';
import type { ChoreItem } from '@/lib/wire';
import { Badge, TickRow } from '@/shared/ds';

interface JobRowProperties {
  job: ChoreItem;
  /**
  Called with what the tick should become.
  */
  onTick: (isDone: boolean) => void;
  /**
  The colour of whoever the job is shown under.
  */
  color?: string;
  size?: 'md' | 'lg';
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
One job: its tick, its title, a daily job's week as squares, and its stars, yellow while the job is open.
*/
export function JobRow({ job, onTick, color, size = 'md' }: JobRowProperties) {
  const isLate = job.due === 'late' && !job.isDone;
  return (
    <TickRow
      label={job.title}
      isDone={job.isDone}
      onChange={onTick}
      size={size}
      {...(color ? { color } : {})}
      {...(isLate ? { detail: 'Late', isDetailUrgent: true } : {})}
      aside={
        <Group gap="sm" wrap="nowrap">
          {job.weekDone ? <WeekSquares days={job.weekDone} /> : null}
          <Badge tone={job.isDone ? 'plain' : 'family'} size={size === 'lg' ? 'lg' : 'md'}>
            {`${job.stars} ★`}
          </Badge>
        </Group>
      }
    />
  );
}

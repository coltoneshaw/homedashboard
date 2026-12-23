import { Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { Badge } from '../base/Badge';
import { Callout } from '../base/Callout';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { Tile } from '../layout/Tile';
import { useFitting } from '../layout/useFitting';
import fit from '../layout/fit.module.css';
import { TickRow } from './TickRow';

interface ListTask {
  id: string;
  title: string;
  /**
  A second line: "For tomorrow's pulled pork".
  */
  detail?: string;
  /**
  When it needs doing by, in words: "Today", "By Thursday".
  */
  due?: string;
  /**
  It is past due, so the due line is drawn in coral.
  */
  isOverdue?: boolean;
  /**
  Stars earned for doing it.
  */
  stars?: number;
  isDone: boolean;
}

interface TaskListBlockProperties {
  /**
  get-ahead: prep for a coming day, on yellow. grabs: jobs nobody owns yet.
  */
  kind: 'get-ahead' | 'grabs';
  tasks: readonly ListTask[];
  onToggle: (id: string, isDone: boolean) => void;
  /**
  Opens the list full screen.
  */
  onOpen?: () => void;
  /**
  Small controls at the end of the label row, such as an add button.
  */
  actions?: ReactNode;
  /**
  What the server said when a tick was refused, shown above the list.
  */
  error?: string | undefined;
}

const copy = {
  'get-ahead': {
    label: 'Get ahead',
    hint: 'For the days ahead',
    empty: 'Nothing to get ahead on.',
  },
  grabs: { label: 'Up for grabs', hint: 'Anyone', empty: 'Nothing up for grabs' },
} as const;

/**
The second line of a row: who did it or what it is for, otherwise when it is due.
*/
function detailOf(task: ListTask): { detail?: string; isDetailUrgent?: boolean } {
  if (task.detail) return { detail: task.detail };
  if (task.due && !task.isDone)
    return { detail: task.due, isDetailUrgent: task.isOverdue ?? false };
  return {};
}

/**
A short list of things for whoever gets to them. "Get ahead" is prep for a
coming day. "Up for grabs" is jobs with no owner: ticking one asks who did
it, and they take the credit.
*/
export function TaskListBlock({
  kind,
  tasks,
  onToggle,
  onOpen,
  actions,
  error,
}: TaskListBlockProperties) {
  const { label, hint, empty } = copy[kind];
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    tasks.map((task) => `${task.id}:${task.detail ?? task.due ?? ''}`).join('|'),
  );
  const count = shown ?? tasks.length;
  return (
    <Tile
      label={label}
      hint={hint}
      tone={kind === 'get-ahead' ? 'sun' : 'plain'}
      {...(onOpen ? { onOpen } : {})}
      {...(actions ? { actions } : {})}
    >
      {error ? (
        <Callout kind="error" title="Could not tick it">
          {error}
        </Callout>
      ) : null}
      {tasks.length === 0 ? <Text tone="quiet">{empty}</Text> : null}
      <Stack gap="xs" ref={ref} className={pick(fit, 'room')}>
        {tasks.slice(0, count).map((task) => (
          <TickRow
            key={task.id}
            label={task.title}
            isDone={task.isDone}
            onChange={(isDone) => {
              onToggle(task.id, isDone);
            }}
            {...detailOf(task)}
            {...(task.stars
              ? {
                  aside: <Badge tone={task.isDone ? 'plain' : 'family'}>{`${task.stars} ★`}</Badge>,
                }
              : {})}
          />
        ))}
        {count < tasks.length ? (
          <MoreLine count={tasks.length - count} {...(onOpen ? { onOpen } : {})} />
        ) : null}
      </Stack>
    </Tile>
  );
}

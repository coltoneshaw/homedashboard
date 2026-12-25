import type { ReactNode } from 'react';
import { Badge } from '../base/Badge';
import { Callout } from '../base/Callout';
import { Text } from '../base/Text';
import { FitList } from '../lists/FitList';
import { Tile } from '../layout/Tile';
import { taskSays } from './taskSays';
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
  /**
  The row is not this reader's to change: drawn with the small lock and not pressable.
  */
  isLocked?: boolean;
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

// Up for grabs has no hint: "Anyone" beside it read as a filter or a person.
const copy: Record<
  'get-ahead' | 'grabs',
  { label: string; hint?: string; empty: string; noun: string }
> = {
  'get-ahead': {
    label: 'Get ahead',
    hint: 'For the days ahead',
    empty: 'Nothing to get ahead on.',
    noun: 'things to get ahead on',
  },
  grabs: {
    label: 'Up for grabs',
    empty: 'Nothing up for grabs',
    noun: 'jobs up for grabs',
  },
};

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
The second line at a fit level. At the one-line level (1) a late due line stays in coral; any
other second line leaves the screen and is still read by a screen reader.
*/
function detailAt(
  task: ListTask,
  level: number,
): { detail?: string; isDetailUrgent?: boolean; isDetailHidden?: boolean } {
  const line = detailOf(task);
  if (level === 0 || line.isDetailUrgent) return line;
  return line.detail ? { ...line, isDetailHidden: true } : line;
}

/**
A short list of things for whoever gets to them. "Get ahead" is prep for a
coming day. "Up for grabs" is jobs with no owner: ticking one asks who did
it, and they take the credit. A short tile draws each row on one line (its
title and stars, no second line) before it leaves one out.
*/
export function TaskListBlock({
  kind,
  tasks,
  onToggle,
  onOpen,
  actions,
  error,
}: TaskListBlockProperties) {
  const { label, hint, empty, noun } = copy[kind];
  return (
    <Tile
      label={label}
      {...(hint === undefined ? {} : { hint })}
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
      <FitList
        label={label}
        noun={noun}
        items={tasks}
        keyOf={(task) => task.id}
        signature={tasks
          .map((task) => `${task.detail ?? task.due ?? ''}${task.isLocked ? ':locked' : ''}`)
          .join('|')}
        {...(onOpen ? { onMore: onOpen } : {})}
        {...(kind === 'grabs' && { levels: 2 })}
      >
        {(task, level) => (
          <TickRow
            label={task.title}
            says={taskSays(task)}
            isDone={task.isDone}
            onChange={(isDone) => {
              onToggle(task.id, isDone);
            }}
            {...(task.isLocked && { isLocked: true })}
            {...detailAt(task, level)}
            {...(task.stars
              ? {
                  aside: <Badge tone={task.isDone ? 'plain' : 'family'}>{`${task.stars} ★`}</Badge>,
                }
              : {})}
          />
        )}
      </FitList>
    </Tile>
  );
}

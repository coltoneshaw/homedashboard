import type { Task, TaskChange, TaskInput } from '@/lib/wire';
import { changeOf } from './taskDraft';

/**
A task as Admin's table and form hold it: ids as strings, no due day as an
empty string.
*/
export interface TaskRow {
  id: string;
  title: string;
  personId: string;
  due: string;
  /**
  The server's words for how often; empty for once.
  */
  repeatLabel: string;
  note: string;
  isDone: boolean;
}

/**
The row for a task the server sent.
*/
export function rowOf(task: Task): TaskRow {
  return {
    id: String(task.id),
    title: task.title,
    personId: String(task.personId),
    due: task.due ?? '',
    repeatLabel: task.repeatLabel,
    note: task.note,
    isDone: task.doneOn !== undefined,
  };
}

/**
What POST /tasks is sent for a new row: no due day or note when none was given.
*/
export function inputOf(row: TaskRow): TaskInput {
  const note = row.note.trim();
  return {
    title: row.title.trim(),
    personId: Number(row.personId),
    ...(row.due !== '' && { due: row.due }),
    ...(note !== '' && { note }),
  };
}

/**
What PATCH /tasks/{id} is sent for a changed row: only what changed, a move
to someone else included. Admin's row does not hold the rule, so it keeps it.
*/
export function rowChangeOf(row: TaskRow, task: Task): TaskChange {
  const personId = Number(row.personId);
  return {
    ...changeOf({ ...row, repeat: task.repeat ?? null }, task),
    ...(personId !== task.personId && { personId }),
  };
}

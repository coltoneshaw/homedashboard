import type { FormField } from '@/shared/ds';
import type { Task, TaskChange } from '@/lib/wire';

/**
A task as the edit form holds it: no due day is an empty string.
*/
export interface TaskDraft {
  title: string;
  due: string;
  note: string;
}

/**
What the edit form asks.
*/
export const taskFields: readonly FormField<TaskDraft>[] = [
  { kind: 'text', key: 'title', label: 'To-do' },
  { kind: 'date', key: 'due', label: 'Due' },
  { kind: 'textarea', key: 'note', label: 'Note' },
];

/**
The form's draft of a task.
*/
export function draftOf(task: Task): TaskDraft {
  return { title: task.title, due: task.due ?? '', note: task.note };
}

/**
What changed, and only that: a due day taken away is `clearDue`.
*/
export function changeOf(draft: TaskDraft, task: Task): TaskChange {
  const title = draft.title.trim();
  const due = task.due ?? '';
  return {
    ...(title !== task.title && { title }),
    ...(draft.due !== due && (draft.due === '' ? { clearDue: true } : { due: draft.due })),
    ...(draft.note !== task.note && { note: draft.note }),
  };
}

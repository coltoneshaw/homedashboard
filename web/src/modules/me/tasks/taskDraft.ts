import { isSameRepeat } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { Day } from '@/lib/dates';
import type { Repeat, Task, TaskChange } from '@/lib/wire';

/**
A task as the edit form holds it: no due day is an empty string, and one that
happens once has no rule.
*/
export interface TaskDraft {
  title: string;
  due: string;
  note: string;
  repeat: Repeat | null;
}

/**
What the edit form asks. A rule counts from the due day, or from today when
there is none, as the server counts it.
*/
export function taskFields(today: Day): readonly FormField<TaskDraft>[] {
  return [
    { kind: 'text', key: 'title', label: 'To-do' },
    { kind: 'date', key: 'due', label: 'Due' },
    {
      kind: 'repeat',
      key: 'repeat',
      label: 'How often',
      start: (draft) => (draft.due === '' ? today : draft.due),
      isAnyDay: true,
    },
    { kind: 'textarea', key: 'note', label: 'Note' },
  ];
}

/**
The form's draft of a task.
*/
export function draftOf(task: Task): TaskDraft {
  return { title: task.title, due: task.due ?? '', note: task.note, repeat: task.repeat ?? null };
}

/**
What changed, and only that: a due day taken away is `clearDue`, and a rule
taken away is `clearRepeat`.
*/
export function changeOf(draft: TaskDraft, task: Task): TaskChange {
  const title = draft.title.trim();
  const due = task.due ?? '';
  const repeat = task.repeat ?? null;
  return {
    ...(title !== task.title && { title }),
    ...(draft.due !== due && (draft.due === '' ? { clearDue: true } : { due: draft.due })),
    ...(draft.note !== task.note && { note: draft.note }),
    ...(!isSameRepeat(draft.repeat, repeat) &&
      (draft.repeat === null ? { clearRepeat: true } : { repeat: draft.repeat })),
  };
}

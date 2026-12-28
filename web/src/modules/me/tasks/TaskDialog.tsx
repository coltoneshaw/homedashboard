import { useRef, useState } from 'react';
import { useNow } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { Button, ConfirmDialog, Dialog, Form, Text } from '@/shared/ds';
import type { Task } from '@/lib/wire';
import { useChangeTask, useRemoveTask, useTasks } from '../api/useTasks';
import { changeOf, draftOf, taskFields } from './taskDraft';

interface TaskDialogProperties {
  personId: number;
  /**
  The task to change; left out, the dialog is closed.
  */
  taskId?: number | undefined;
  onClose: () => void;
}

/**
Changes one of a person's tasks, or removes it. The server says who may: a
refusal shows in the form in its words, and one a parent could undo asks for
a parent's PIN on its own (lib/api).
*/
export function TaskDialog({ personId, taskId, onClose }: TaskDialogProperties) {
  return (
    <Dialog opened={taskId !== undefined} onClose={onClose} title="Edit to-do">
      {taskId === undefined ? null : (
        <TaskBody personId={personId} taskId={taskId} onClose={onClose} />
      )}
    </Dialog>
  );
}

function TaskBody({ personId, taskId, onClose }: TaskDialogProperties & { taskId: number }) {
  const tasks = useTasks(personId);
  return (
    <QueryState query={tasks} errorTitle="Could not load the to-do">
      {({ items }) => {
        const task = items.find((each) => each.id === taskId);
        return task ? (
          <TaskForm task={task} onClose={onClose} />
        ) : (
          <Text tone="quiet">That to-do is gone.</Text>
        );
      }}
    </QueryState>
  );
}

function TaskForm({ task, onClose }: { task: Task; onClose: () => void }) {
  const { today } = useNow();
  const change = useChangeTask();
  const remove = useRemoveTask();
  const [draft, setDraft] = useState(() => draftOf(task));
  const [isAsking, setAsking] = useState(false);
  // A second tap before the first answer is back sends nothing.
  const sending = useRef(false);
  return (
    <Form
      fields={taskFields(today)}
      value={draft}
      onChange={setDraft}
      isBusy={change.isPending}
      error={change.error?.message}
      onCancel={onClose}
      footStart={
        <>
          <Button
            kind="soft-danger"
            disabled={remove.isPending}
            onClick={() => {
              setAsking(true);
            }}
          >
            Delete
          </Button>
          <ConfirmDialog
            opened={isAsking}
            onClose={() => {
              setAsking(false);
            }}
            title={`Delete ${task.title}?`}
            confirmLabel="Delete"
            onConfirm={async () => {
              await remove.mutateAsync(task.id);
              onClose();
            }}
          >
            This cannot be undone.
          </ConfirmDialog>
        </>
      }
      onSubmit={(value) => {
        const changed = changeOf(value, task);
        if (Object.keys(changed).length === 0) {
          onClose();
          return;
        }
        if (sending.current) return;
        sending.current = true;
        change.mutate(
          { id: task.id, change: changed },
          {
            onSuccess: onClose,
            onSettled: () => {
              sending.current = false;
            },
          },
        );
      }}
    />
  );
}

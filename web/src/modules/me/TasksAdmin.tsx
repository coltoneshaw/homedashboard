import { CrudAdmin, personChoices, PersonCell, useAdminPeople } from '@/shared/admin';
import { Badge } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import { useAddTask, useChangeTask, useRemoveTask, useTasks } from './api/useTasks';
import { inputOf, rowChangeOf, rowOf } from './tasks/taskRow';
import type { TaskRow } from './tasks/taskRow';

/**
Admin, Tasks: every open to-do in the family, and the ones done this week,
as the server keeps them. A parent adds, changes, moves and removes them
here; ticking is on each person's list.
*/
export function TasksAdmin() {
  const tasks = useTasks();
  const people = useAdminPeople();
  const add = useAddTask();
  const change = useChangeTask();
  const remove = useRemoveTask();
  // A new task starts on the first person: the list never shows nobody picked.
  // Until the server has named the family there is nobody, and nothing is sent.
  const blank: TaskRow = {
    id: '',
    title: '',
    personId: people[0]?.id ?? '',
    due: '',
    repeatLabel: '',
    note: '',
    isDone: false,
  };
  return (
    <QueryState query={tasks} errorTitle="Could not load the tasks">
      {({ items }) => (
        <CrudAdmin
          title="Tasks"
          about="Each person's to-dos."
          addLabel="Add a task"
          rows={items.map((task) => rowOf(task))}
          blank={blank}
          nameOf={(task) => task.title}
          columns={[
            { header: 'Task', cell: (task) => task.title },
            {
              header: 'Who',
              cell: (task) => (
                <PersonCell
                  person={people.find((person) => person.id === task.personId)}
                  nobody="Not here any more"
                />
              ),
            },
            { header: 'Due', cell: (task) => (task.due === '' ? '' : shortDay(task.due)) },
            { header: 'How often', cell: (task) => task.repeatLabel },
            {
              header: 'Done',
              cell: (task) =>
                task.isDone ? <Badge tone="good">Done</Badge> : <Badge tone="plain">To do</Badge>,
            },
          ]}
          fields={[
            { kind: 'text', key: 'title', label: 'Task', isRequired: true },
            { kind: 'select', key: 'personId', label: 'Who', options: personChoices(people) },
            { kind: 'date', key: 'due', label: 'Due' },
            { kind: 'textarea', key: 'note', label: 'Note' },
          ]}
          onAdd={(row) =>
            row.personId === ''
              ? Promise.reject(new Error('Pick who it is for.'))
              : add.mutateAsync(inputOf(row))
          }
          onSave={(row) => {
            const task = items.find((each) => String(each.id) === row.id);
            if (!task) return;
            const changed = rowChangeOf(row, task);
            if (Object.keys(changed).length === 0) return;
            return change.mutateAsync({ id: task.id, change: changed });
          }}
          onRemove={(id) => remove.mutateAsync(Number(id))}
        />
      )}
    </QueryState>
  );
}

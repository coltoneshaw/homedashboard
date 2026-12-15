import { Badge } from '@mantine/core';
import { CrudAdmin, personChoices, PersonCell, rowActions, useAdminPeople } from '@/shared/admin';
import { useTaskRows } from './tasksStore';
import type { TaskRow } from './tasksStore';

/**
Admin, Tasks: one-off to-dos and who they belong to.
*/
export function TasksAdmin() {
  const [tasks, setTasks] = useTaskRows();
  const [people] = useAdminPeople();
  const blank: TaskRow = { id: '', title: '', personId: '', due: '', isDone: false };
  return (
    <CrudAdmin
      title="Tasks"
      about="To-dos that happen once. Chores are the ones that come back."
      addLabel="Add a task"
      rows={tasks}
      blank={blank}
      nameOf={(task) => task.title}
      columns={[
        { header: 'Task', cell: (task) => task.title },
        {
          header: 'Who',
          cell: (task) => (
            <PersonCell
              person={people.find((person) => person.id === task.personId)}
              nobody="Anyone"
            />
          ),
        },
        { header: 'Due', cell: (task) => task.due },
        {
          header: 'Done',
          cell: (task) =>
            task.isDone ? (
              <Badge color="green">Done</Badge>
            ) : (
              <Badge variant="default">To do</Badge>
            ),
        },
      ]}
      fields={[
        { kind: 'text', key: 'title', label: 'Task', isRequired: true },
        { kind: 'select', key: 'personId', label: 'Who', options: personChoices(people, 'Anyone') },
        { kind: 'text', key: 'due', label: 'Due', description: 'Like "Friday"' },
        { kind: 'switch', key: 'isDone', label: 'Done' },
      ]}
      {...rowActions(tasks, setTasks)}
    />
  );
}

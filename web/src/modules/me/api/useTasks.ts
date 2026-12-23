import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { TaskChange, TaskInput } from '@/lib/wire';

const keys = keysFor('me');

/**
Tasks as the edit form and Admin need them: the real due day, the note and
who gave it. One person's, or everyone's when no one is named. What the
task routes tell `me` makes it stale.
*/
export function useTasks(personId?: number) {
  const query = personId === undefined ? {} : { personId };
  return useQuery({
    queryKey: keys.list(query),
    queryFn: () => api('GET /tasks', { query }),
  });
}

/**
Adds a task for someone. The server says who may.
*/
export function useAddTask() {
  return useChange('POST /tasks', (body: TaskInput) => ({ body }));
}

/**
Changes a task: only what is sent changes.
*/
export function useChangeTask() {
  return useChange('PATCH /tasks/{id}', (given: { id: number; change: TaskChange }) => ({
    path: { id: given.id },
    body: given.change,
  }));
}

/**
Removes a task.
*/
export function useRemoveTask() {
  return useChange('DELETE /tasks/{id}', (id: number) => ({ path: { id } }));
}

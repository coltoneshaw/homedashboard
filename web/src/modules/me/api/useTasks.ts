import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { TaskChange, TaskInput } from '@/lib/wire';

const keys = keysFor('me');

/**
One person's tasks as the edit form needs them: the real due day, the note
and who gave it. What the task routes tell `me` makes it stale.
*/
export function useTasks(personId: number) {
  return useQuery({
    queryKey: keys.list({ personId }),
    queryFn: () => api('GET /tasks', { query: { personId } }),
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

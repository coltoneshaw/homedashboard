import { useChange } from '@/lib/useChange';
import type { ChoreJobInput } from '@/lib/wire';

/**
Adds a job to the list.
*/
export function useAddChoreJob() {
  return useChange('POST /chores/jobs', (body: ChoreJobInput) => ({ body }));
}

/**
Changes a job: every field, sent whole.
*/
export function useChangeChoreJob() {
  return useChange('PUT /chores/jobs/{id}', (given: { id: number; job: ChoreJobInput }) => ({
    path: { id: given.id },
    body: given.job,
  }));
}

/**
Removes a job from the list.
*/
export function useRemoveChoreJob() {
  return useChange('DELETE /chores/jobs/{id}', (id: number) => ({ path: { id } }));
}

/**
Puts the jobs in a new order: every active job's id once.
*/
export function useOrderChoreJobs() {
  return useChange('PUT /chores/jobs/order', (ids: readonly number[]) => ({
    body: { ids: [...ids] },
  }));
}

/**
A parent's undo of a done job. The stars it earned go back out of the bank.
*/
export function useUndoChoreTick() {
  return useChange('DELETE /chores/ticks/{id}', (id: number) => ({ path: { id } }));
}

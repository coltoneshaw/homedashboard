import { createSampleStore } from '@/lib/sampleStore';
import { sampleChores, sampleChoresDone } from './choresFixtures';

const store = createSampleStore<Readonly<Record<string, boolean>>>(sampleChoresDone);

/**
Everyone's jobs with what is ticked, shared by the Chores screen and each
person's own tiles until the Chores endpoints exist.
*/
export function useChores() {
  const done = store.useValue();
  return {
    people: sampleChores.map((person) => ({
      ...person,
      weekly: person.weekly.map((chore) => ({ ...chore, isDone: done[chore.id] ?? false })),
      monthly: person.monthly.map((chore) => ({ ...chore, isDone: done[chore.id] ?? false })),
    })),
    toggle: (id: string, isDone: boolean) => {
      store.change((previous) => ({ ...previous, [id]: isDone }));
    },
  };
}

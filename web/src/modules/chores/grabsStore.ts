import { createSampleStore } from '@/lib/sampleStore';
import { samplePeople } from '@/shared/ds';
import { sampleGrabs } from './choresFixtures';

/**
Who did each up-for-grabs job, by the job's id. A job nobody is named for is still to do.
*/
const store = createSampleStore<Readonly<Record<string, number>>>({});

/**
The jobs nobody owns and who has done them, shared by every board that
shows them until the Chores endpoints exist.
*/
export function useGrabs() {
  const doneBy = store.useValue();
  return {
    tasks: sampleGrabs.map((task) => {
      const by = samplePeople.find((person) => person.id === doneBy[task.id]);
      return { ...task, isDone: by !== undefined, ...(by && { detail: `${by.name} did it`, by }) };
    }),
    credit: (taskId: string, personId: number) => {
      store.change((previous) => ({ ...previous, [taskId]: personId }));
    },
    undo: (taskId: string) => {
      store.change((previous) =>
        Object.fromEntries(Object.entries(previous).filter(([id]) => id !== taskId)),
      );
    },
  };
}

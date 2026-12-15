import { createSampleStore } from '@/lib/sampleStore';
import { sampleHave } from './mealsFixtures';

const store = createSampleStore<Readonly<Record<string, boolean>>>(sampleHave);

/**
What is ticked for the week's dinners: an ingredient that is in the house,
a grocery that is in the trolley, a step done ahead. Shared by every screen
until the Meals endpoints exist.
*/
export function useHave() {
  const have = store.useValue();
  return {
    have,
    tick: (id: string, isDone: boolean) => {
      store.change((previous) => ({ ...previous, [id]: isDone }));
    },
  };
}

import { createSampleStore } from '@/lib/sampleStore';
import { useChores } from './choresStore';
import { useGrabs } from './grabsStore';

const spent = createSampleStore(0);

/**
The family's star bank: one star for each star earned, in the colour of
whoever earned it, less what has been spent. Shared by the bank tile and the
rewards tile until the Rewards endpoints exist.
*/
export function useStarBank() {
  const { people } = useChores();
  const { tasks: grabs } = useGrabs();
  const gone = spent.useValue();
  const earned = [
    ...people.flatMap((person) =>
      [...person.weekly, ...person.monthly]
        .filter((chore) => chore.isDone)
        .flatMap((chore) => Array.from({ length: chore.stars }, () => person.color)),
    ),
    ...grabs.flatMap((task) => {
      const { by } = task;
      return by ? Array.from({ length: task.stars }, () => by.color) : [];
    }),
  ];
  return {
    bank: earned.slice(gone),
    spend: (cost: number) => {
      spent.change((previous) => previous + cost);
    },
  };
}

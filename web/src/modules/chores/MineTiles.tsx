import { useFamily, useFrame } from '@/shared/board';
import { useChores } from './choresStore';
import { MyJobs, MyStars } from './MyJobs';

/**
The jobs of the person a board is for, or nothing on a board that is nobody's.
*/
function useMine() {
  const { people: family } = useFamily();
  const personId = useFrame()?.personId;
  const { people, toggle } = useChores();
  const mine = people.find((person) => person.id === personId);
  const who = family.find((person) => person.id === personId);
  return mine && who ? { mine, who, toggle } : undefined;
}

/**
One person's jobs on their own board.
*/
export function MyJobsTile() {
  const found = useMine();
  if (!found) return null;
  const { mine, toggle } = found;
  return (
    <MyJobs color={mine.color} weekly={mine.weekly} monthly={mine.monthly} onToggle={toggle} />
  );
}

/**
The stars one person has earned from their jobs, on their own board.
*/
export function MyStarsTile() {
  const found = useMine();
  if (!found) return null;
  const { mine, who } = found;
  const jobs = [...mine.weekly, ...mine.monthly];
  return (
    <MyStars
      label={who.isKid ? 'Stars I earned this week' : 'My stars this week'}
      color={mine.color}
      earned={jobs.filter((job) => job.isDone).reduce((sum, job) => sum + job.stars, 0)}
      total={jobs.reduce((sum, job) => sum + job.stars, 0)}
    />
  );
}

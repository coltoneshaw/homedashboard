import type { SheetProperties } from '@/shared/board';
import { useFamily } from '@/shared/board';
import { PersonHead, Sheet } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { Body } from './MyJobsTile';
import { splitJobs } from './mineJobs';

function Loaded({ personId, color, name }: { personId: number; color?: string; name?: string }) {
  const query = useChoresBoard();
  return (
    <QueryState query={query} errorTitle="Could not load jobs">
      {(board) => (
        <Body board={board} personId={personId} color={color} name={name} size="all" />
      )}
    </QueryState>
  );
}

/**
One person's jobs, every row, in the same groups as their tile: what "+N more"
on the tile opens, over the page. The subject is the person's id.
*/
export function PersonJobsSheet({ subject, onClose }: SheetProperties) {
  const personId = subject === undefined ? undefined : Number(subject);
  const person = useFamily().people.find((each) => each.id === personId);
  const board = useChoresBoard().data;
  const jobs = board?.people.find((each) => each.personId === personId);
  const today = jobs ? splitJobs(jobs).today : [];
  const title = person ? `${person.name}'s jobs` : 'Jobs';
  return (
    <Sheet
      isPopOut
      isOpen={subject !== undefined}
      onClose={onClose}
      title={title}
      {...(person && {
        headColor: person.color,
        head: (
          <PersonHead
            name={person.name}
            color={person.color}
            title={title}
            left={today.filter((job) => !job.isDone).length}
            total={today.length}
            stars={jobs?.starsThisWeek}
          />
        ),
      })}
    >
      {personId === undefined ? null : (
        <Loaded
          personId={personId}
          {...(person && { color: person.color, name: person.name })}
        />
      )}
    </Sheet>
  );
}

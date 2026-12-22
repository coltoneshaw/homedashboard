import { useNavigate } from 'react-router';
import { BoardPage, KidGate, useFamily } from '@/shared/board';

/**
A kid's own Money page, opened at `/money?kid=<id>`. At the wall it asks for that kid's own PIN first and
fetches nothing of theirs until it is right; on their own phone, signed in as
themselves, there is no ask. The tiles are another task: they slot in as the
board's defaults.
*/
export function KidMoneyGate({ personId }: { personId: number }) {
  const navigate = useNavigate();
  const { people } = useFamily();
  const kid = people.find((person) => person.id === personId);
  return (
    <KidGate
      personId={personId}
      onClose={() => {
        void navigate('/today');
      }}
    >
      <BoardPage
        key={personId}
        board={`money.kid.${String(personId)}`}
        defaults={[]}
        title={`${kid?.name ?? 'My'}'s money`}
        personId={personId}
      />
    </KidGate>
  );
}

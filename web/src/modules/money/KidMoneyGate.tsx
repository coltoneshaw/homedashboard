import { useNavigate } from 'react-router';
import { KidGate } from '@/shared/board';
import { KidMoneyPage } from './KidMoneyPage';

/**
A kid's own Money page, opened at `/money?kid=<id>`. At the wall it asks for that kid's own PIN first and
fetches nothing of theirs until it is right; on their own phone, signed in as
themselves, there is no ask. The tiles are `KidMoneyPage`'s.
*/
export function KidMoneyGate({ personId }: { personId: number }) {
  const navigate = useNavigate();
  return (
    <KidGate
      personId={personId}
      onClose={() => {
        void navigate('/today');
      }}
    >
      <KidMoneyPage personId={personId} />
    </KidGate>
  );
}

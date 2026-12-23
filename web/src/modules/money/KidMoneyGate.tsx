import { useNavigate } from 'react-router';
import { KidGate, Page } from '@/shared/board';
import { KidMoneyPage } from './KidMoneyPage';
import { useKidFrame } from './useKidFrame';

/**
A kid's own Money page, opened at `/money?kid=<id>`. At a wall nobody is
signed in to, it asks for that kid's own PIN first and fetches nothing of
theirs until it is right. Anyone signed in goes straight to the tiles, which
name the kid; the server answers a parent and the kid, and refuses another kid.
The tiles are `KidMoneyPage`'s.
*/
export function KidMoneyGate({ personId }: { personId: number }) {
  const navigate = useNavigate();
  const frame = useKidFrame(personId);
  return (
    <KidGate
      personId={personId}
      purpose="your money"
      backdrop={<Page {...frame}>{null}</Page>}
      onClose={() => {
        void navigate('/today');
      }}
    >
      <KidMoneyPage personId={personId} />
    </KidGate>
  );
}

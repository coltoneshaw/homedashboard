import { useEffect } from 'react';
import { markDrawn } from '@/lib/drawn';
import { useSession } from '@/shared/board';

/**
Marks the page drawn once the server has said who this screen is, either
way: the shell then shows the dock, the claim code, or words saying the
session could not be read. Not before: a page still waiting on its first
answer is blank, and `public/loadAgain.js` loads it again. It sits outside
the ErrorBoundary, so a fault in the shell does not keep the mark back; the
boundary's page loads itself again.
*/
export function Drawn() {
  const session = useSession();
  const isAnswered = session.data !== undefined || session.error !== null;
  useEffect(() => {
    if (isAnswered) markDrawn();
  }, [isAnswered]);
  return null;
}

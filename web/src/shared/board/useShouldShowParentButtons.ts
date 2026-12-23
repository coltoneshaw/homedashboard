import type { Session } from '@/lib/wire';
import { useSession } from './useSession';

/**
Whether a screen with this session draws the buttons that change what only a
parent changes (add a job, add or edit a goal). A signed-in parent sees them,
and so does an enrolled wall with nobody signed in: there, the write is
refused with parent_needed and lib/api asks for a parent's PIN. A signed-in
kid, or any person who is not a parent, does not; nor does a browser that is
not enrolled or a service token. A locked screen follows the same rule by who
is signed in.

It decides only what is drawn. It is not a permission: the server's
parent_needed answer is the judge of every write.
*/
export function shouldShowParentButtons(session: Session | undefined): boolean {
  if (session?.authenticated !== true) return false;
  // A parent is a person: an admin service token has canAdmin too, and gets none.
  if (session.canAdmin) return session.kind === 'pin' || session.kind === 'sso';
  return session.kind === 'device' && session.personId === undefined;
}

/**
`shouldShowParentButtons` for the session this screen has now.
*/
export function useShouldShowParentButtons(): boolean {
  return shouldShowParentButtons(useSession().data);
}

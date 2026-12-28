import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { HereHost } from './HereHost';
import { IdleSeat } from './idle/IdleSeat';
import { LockHost } from './LockHost';
import { ParentOnly } from './ParentOnly';
import { ServerAway } from './ServerAway';
import { StayContext } from './useIdle';
import { useSession } from './useSession';

interface ParentPlaceProperties {
  /**
  What it is, as the PIN question names it: "Admin".
  */
  name: string;
  children: ReactNode;
}

/**
A parents' console that is not a wall page (Admin), drawn by its own shell.
It holds what is behind it for a parent (`ParentOnly`) and brings the
rules every shell has (`ShellRules`), so no page of a wall escapes them: after a PIN session's idle seconds (longer while a form has unsaved
text, never past `unsavedLimitSeconds`) the screen forgets who is here and a
wall goes to its photos. And when the parent who was here is gone, however
it ended (idle, the server's own limits, signing out), a wall goes to Today
rather than leave its parents' console standing open.
*/
export function ParentPlace({ name, children }: ParentPlaceProperties) {
  const session = useSession().data;
  const navigate = useNavigate();
  const isWall = session?.deviceKind === 'wall';
  const isParent = session?.canAdmin === true && session.personId !== undefined;
  const [hadParent, setHadParent] = useState(isParent);
  if (isParent && !hadParent) setHadParent(true);
  const isLeft = isWall && hadParent && !isParent;
  useEffect(() => {
    if (isLeft) void navigate('/today', { replace: true });
  }, [isLeft, navigate]);
  return (
    <StayContext value="parent">
      <ParentOnly name={name}>
        <ServerAway />
        {children}
      </ParentOnly>
      <ShellRules />
    </StayContext>
  );
}

/**
What every shell that is not the wall's own `Screen` mounts (Admin, and the
plain pages: status, the enroll link, Page not found), as `Screen` does:
- the PIN pad (`LockHost`): a write the server says only a parent may make
  asks for a parent's PIN, and a change on a locked screen asks too. Without
  it `lib/api.ts` has nobody to ask, and a parent in Admin gets "This needs a
  parent." with no pad;
- the rules for a screen nobody is using: it forgets who is here after its
  idle seconds, and on a wall, only there, the photos come. A browser in
  one of these places stays as it is.
*/
export function ShellRules() {
  const session = useSession().data;
  // A browser nobody has enrolled has nobody to forget and no photos.
  const isEnrolled = session?.authenticated === true;
  const isWall = session?.deviceKind === 'wall';
  return (
    <>
      <LockHost />
      {isEnrolled && isWall ? <IdleSeat /> : null}
      {isEnrolled ? <HereHost /> : null}
    </>
  );
}

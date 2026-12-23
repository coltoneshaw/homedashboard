import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { HereHost } from './HereHost';
import { IdleHost } from './idle/IdleHost';
import { ParentOnly } from './ParentOnly';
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
wall's rules for a screen nobody is using, so no page of a screen escapes
them: after a PIN session's idle seconds (longer while a form has unsaved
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
      <ParentOnly name={name}>{children}</ParentOnly>
      <IdleHost />
      <HereHost />
    </StayContext>
  );
}

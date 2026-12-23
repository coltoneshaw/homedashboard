import { useCallback, useEffect, useRef, useState } from 'react';
import { useRegistry } from './registry';
import type { Sheet } from './sheet';
import { useOpenSheet } from './useOpenSheet';
import { useSession } from './useSession';

/**
How long a sheet that has just closed stays mounted: longer than its fade out.
*/
const LEAVING = 1000;

/**
The sheet the address names, and nothing else. A closed sheet is not
mounted, so it asks the server for nothing and runs no timers: a page
fetches only what its own tiles show. One that has just closed stays a
moment so it can fade out, however many open and close meanwhile, and a
sheet that opens is mounted closed first so it can fade in. An open sheet
closes when the person signed in changes: it was opened by, and drawn for,
whoever was here before.
*/
export function SheetHost() {
  const { sheets } = useRegistry();
  const { openId, subject, close } = useOpenSheet();
  const session = useSession().data;
  const reader = session === undefined ? undefined : (session.personId ?? null);
  const was = useRef(reader);
  useEffect(() => {
    if (reader === undefined) return;
    const before = was.current;
    was.current = reader;
    if (before !== undefined && before !== reader && openId !== undefined) close();
  }, [reader, openId, close]);
  // Every sheet mounted now: the open one and any still fading out.
  const [kept, setKept] = useState<readonly string[]>([]);
  if (openId !== undefined && !kept.includes(openId)) setKept([...kept, openId]);
  // Its identity is what each sheet's fade-out timer waits on.
  const forget = useCallback((id: string) => {
    setKept((was) => was.filter((each) => each !== id));
  }, []);
  return sheets
    .filter((sheet) => sheet.id === openId || kept.includes(sheet.id))
    .map((sheet) => (
      <HeldSheet
        key={sheet.id}
        sheet={sheet}
        isOpen={sheet.id === openId}
        subject={subject}
        onClose={close}
        onGone={forget}
      />
    ));
}

interface HeldSheetProperties {
  sheet: Sheet;
  isOpen: boolean;
  subject: string | undefined;
  onClose: () => void;
  /**
  Called with the sheet's id once it has closed and faded out.
  */
  onGone: (id: string) => void;
}

/**
One sheet, given its subject a frame after it mounts, so it opens rather
than appears, and let go a while after it closes.
*/
function HeldSheet({ sheet, isOpen, subject, onClose, onGone }: HeldSheetProperties) {
  const [isMounted, setIsMounted] = useState(false);
  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      setIsMounted(true);
    });
    return () => {
      cancelAnimationFrame(frame);
    };
  }, []);
  useEffect(() => {
    if (isOpen) return;
    const timer = setTimeout(() => {
      onGone(sheet.id);
    }, LEAVING);
    return () => {
      clearTimeout(timer);
    };
  }, [isOpen, onGone, sheet.id]);
  return <sheet.Component subject={isOpen && isMounted ? subject : undefined} onClose={onClose} />;
}

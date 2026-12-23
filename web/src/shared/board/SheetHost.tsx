import { useEffect, useState } from 'react';
import { useRegistry } from './registry';
import type { Sheet } from './sheet';
import { useOpenSheet } from './useOpenSheet';

/**
How long a sheet that has just closed stays mounted: longer than its fade out.
*/
const LEAVING = 1000;

/**
The sheet the address names, and nothing else. A closed sheet is not
mounted, so it asks the server for nothing and runs no timers: a page
fetches only what its own tiles show. One that has just closed stays a
moment so it can fade out, and a sheet that opens is mounted closed first
so it can fade in.
*/
export function SheetHost() {
  const { sheets } = useRegistry();
  const { openId, subject, close } = useOpenSheet();
  const [shown, setShown] = useState(openId);
  const [leaving, setLeaving] = useState<string>();
  if (openId !== shown) {
    setShown(openId);
    setLeaving(shown);
  }
  useEffect(() => {
    if (leaving === undefined) return;
    const timer = setTimeout(() => {
      setLeaving(undefined);
    }, LEAVING);
    return () => {
      clearTimeout(timer);
    };
  }, [leaving]);
  return sheets
    .filter((sheet) => sheet.id === openId || sheet.id === leaving)
    .map((sheet) => (
      <HeldSheet
        key={sheet.id}
        sheet={sheet}
        subject={sheet.id === openId ? subject : undefined}
        onClose={close}
      />
    ));
}

interface HeldSheetProperties {
  sheet: Sheet;
  subject: string | undefined;
  onClose: () => void;
}

/**
One sheet, given its subject a frame after it mounts, so it opens rather
than appears.
*/
function HeldSheet({ sheet, subject, onClose }: HeldSheetProperties) {
  const [isMounted, setIsMounted] = useState(false);
  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      setIsMounted(true);
    });
    return () => {
      cancelAnimationFrame(frame);
    };
  }, []);
  return <sheet.Component subject={isMounted ? subject : undefined} onClose={onClose} />;
}

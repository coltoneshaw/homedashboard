import { useSearchParams } from 'react-router';

/**
The address keeps which sheet is open and what it shows, so a link or the
back button leads to the same view.
*/
const SHEET = 'sheet';
const SUBJECT = 'subject';

/**
The sheet the address asks for, and how to open and close one. Any tile on
any board opens another module's sheet through this, by id, without
importing it.
*/
export function useOpenSheet() {
  const [parameters, setParameters] = useSearchParams();
  return {
    openId: parameters.get(SHEET) ?? undefined,
    subject: parameters.get(SUBJECT) ?? undefined,
    open: (id: string, subject = '') => {
      setParameters((previous) => {
        const next = new URLSearchParams(previous);
        next.set(SHEET, id);
        next.set(SUBJECT, subject);
        return next;
      });
    },
    close: () => {
      setParameters((previous) => {
        const next = new URLSearchParams(previous);
        next.delete(SHEET);
        next.delete(SUBJECT);
        return next;
      });
    },
  };
}

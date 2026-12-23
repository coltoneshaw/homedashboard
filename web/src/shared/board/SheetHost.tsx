import { useRegistry } from './registry';
import { useOpenSheet } from './useOpenSheet';

/**
Every sheet the modules offer, kept mounted. The one the address names is given its subject.
*/
export function SheetHost() {
  const { sheets } = useRegistry();
  const { openId, subject, close } = useOpenSheet();
  return sheets.map((sheet) => (
    <sheet.Component
      key={sheet.id}
      subject={sheet.id === openId ? subject : undefined}
      onClose={close}
    />
  ));
}

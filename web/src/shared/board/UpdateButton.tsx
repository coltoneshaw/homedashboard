import { Button } from '@/shared/ds';
import { updateNow, useIsUpdateOverdue } from '@/lib/newVersion';

/**
Shown in the header only when a new version has waited more than five
minutes for a quiet moment to reload in. Tapped, it reloads at once.
*/
export function UpdateButton() {
  if (!useIsUpdateOverdue()) return null;
  return (
    <Button kind="soft" size="sm" onClick={updateNow}>
      Update
    </Button>
  );
}

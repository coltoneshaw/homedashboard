import { Button } from '@/shared/ds';
import { updateNow, useUpdateWords, useIsUpdateOverdue } from '@/lib/newVersion';

/**
Shown in the header only when a new version has waited more than a
minute for a quiet moment to reload in. Tapped, it reloads as soon as the
new version has come down whole, and says so until then.
*/
export function UpdateButton() {
  const words = useUpdateWords();
  if (!useIsUpdateOverdue()) return null;
  return (
    <Button kind="soft" size="sm" onClick={updateNow}>
      {words}
    </Button>
  );
}

import { IconLock } from '@tabler/icons-react';
import { Icon } from '@/shared/ds';

/**
The small lock on a control a parent has marked: it asks for their PIN. An
icon with a name, so it is not color alone.
*/
export function NeedsPin() {
  return <Icon of={IconLock} size="xs" tone="quiet" label="Needs a parent's PIN" />;
}

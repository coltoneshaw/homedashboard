import { Group } from '@mantine/core';
import { Badge, PersonAvatar } from '@/shared/ds';
import type { Who } from './goalLines';

/**
Whose a line is: each owner's face, or "All" for a goal of the whole family.
*/
export function WhoMark({ owners }: { owners: readonly Who[] }) {
  if (owners.length === 0) return <Badge tone="family">All</Badge>;
  return (
    <Group gap="xs" wrap="nowrap" flex="0 0 auto">
      {owners.map((owner) => (
        <PersonAvatar key={owner.id} name={owner.name} color={owner.color} size="sm" />
      ))}
    </Group>
  );
}

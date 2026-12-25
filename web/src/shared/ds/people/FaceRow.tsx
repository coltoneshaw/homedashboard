import { Group } from '@mantine/core';
import { PersonAvatar } from './PersonAvatar';

interface FaceRowProperties {
  people: readonly { id: string | number; name: string; color: string }[];
}

/**
Whose something is: each person's small face, in one row that never wraps.
*/
export function FaceRow({ people }: FaceRowProperties) {
  return (
    <Group gap="xs" wrap="nowrap" flex="0 0 auto">
      {people.map((person) => (
        <PersonAvatar key={person.id} name={person.name} color={person.color} size="sm" />
      ))}
    </Group>
  );
}

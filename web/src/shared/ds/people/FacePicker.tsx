import { Group, Stack, UnstyledButton } from '@mantine/core';
import { Title } from '../base/Title';
import { PersonAvatar } from './PersonAvatar';

interface FacePickerProperties {
  people: readonly { id: number; name: string; color: string }[];
  onPick: (id: number) => void;
}

/**
Big faces to tap: "Who did it?" after an up-for-grabs job, and "Who are
you?" before a PIN.
*/
export function FacePicker({ people, onPick }: FacePickerProperties) {
  return (
    <Group gap="xl" justify="center">
      {people.map((person) => (
        <UnstyledButton
          key={person.id}
          onClick={() => {
            onPick(person.id);
          }}
        >
          <Stack gap="xs" align="center">
            <PersonAvatar name={person.name} color={person.color} size="xl" />
            <Title order={4}>{person.name}</Title>
          </Stack>
        </UnstyledButton>
      ))}
    </Group>
  );
}

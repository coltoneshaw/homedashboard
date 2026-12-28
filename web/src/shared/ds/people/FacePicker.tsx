import { SimpleGrid, UnstyledButton } from '@mantine/core';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { PersonAvatar } from './PersonAvatar';
import classes from './FacePicker.module.css';

interface FacePickerProperties {
  people: readonly { id: number; name: string; color: string }[];
  onPick: (id: number) => void;
}

/**
Each person a card in their color, a big face and their name to tap: "Who is it?" after an up-for-grabs job, and "Who are
you?" before a PIN.
*/
export function FacePicker({ people, onPick }: FacePickerProperties) {
  return (
    <SimpleGrid cols={{ base: Math.min(people.length, 2), sm: Math.min(people.length, 4) }} spacing="md">
      {people.map((person) => (
        <UnstyledButton
          key={person.id}
          className={pick(classes, 'card')}
          bg={person.color}
          onClick={() => {
            onPick(person.id);
          }}
        >
          <PersonAvatar name={person.name} color={person.color} size="xl" />
          <Title order={3}>{person.name}</Title>
        </UnstyledButton>
      ))}
    </SimpleGrid>
  );
}

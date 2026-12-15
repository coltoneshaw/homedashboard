import { Group, TextInput } from '@mantine/core';
import { useState } from 'react';
import { Button } from '../base/Button';

interface StockAdderProperties {
  /**
  Adds a meal that is in the house, by name.
  */
  onAdd: (name: string) => void;
}

/**
Adds a meal we already have, such as a frozen lasagna, so it can be picked
for a dinner. Adding the same name again counts one more.
*/
export function StockAdder({ onAdd }: StockAdderProperties) {
  const [name, setName] = useState('');
  const add = () => {
    const trimmed = name.trim();
    if (trimmed === '') return;
    onAdd(trimmed);
    setName('');
  };
  return (
    <Group gap="xs" wrap="nowrap" align="flex-end">
      <TextInput
        flex={1}
        aria-label="A meal we have"
        placeholder="Frozen lasagna"
        value={name}
        onChange={(event) => {
          setName(event.currentTarget.value);
        }}
        onKeyDown={(event) => {
          if (event.key === 'Enter') add();
        }}
      />
      <Button kind="family" onClick={add} disabled={name.trim() === ''}>
        Add
      </Button>
    </Group>
  );
}

import { ActionIcon, Group, Text } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';

interface NumberStepperProperties {
  /**
  What the number is, for the buttons' names: "Price".
  */
  label: string;
  value: number;
  onChange: (value: number) => void;
  step?: number;
  min?: number;
  max?: number;
}

/**
A number changed with a minus and a plus, in fixed steps: a reward's price in
fives, a count of stars. Easier than typing on a phone.
*/
export function NumberStepper({
  label,
  value,
  onChange,
  step = 1,
  min = 0,
  max = Number.MAX_SAFE_INTEGER,
}: NumberStepperProperties) {
  return (
    <Group gap="xs" wrap="nowrap">
      <ActionIcon
        variant="default"
        size="lg"
        aria-label={`Less: ${label}`}
        disabled={value - step < min}
        onClick={() => {
          onChange(value - step);
        }}
      >
        <IconMinus size={16} />
      </ActionIcon>
      <Text fw={700} miw={36} ta="center" aria-live="polite" aria-label={`${label}: ${value}`}>
        {value}
      </Text>
      <ActionIcon
        variant="default"
        size="lg"
        aria-label={`More: ${label}`}
        disabled={value + step > max}
        onClick={() => {
          onChange(value + step);
        }}
      >
        <IconPlus size={16} />
      </ActionIcon>
    </Group>
  );
}

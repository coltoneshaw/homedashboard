import { Box, Button, PinInput, SimpleGrid, Stack, Text, VisuallyHidden } from '@mantine/core';
import { IconBackspace } from '@tabler/icons-react';
import { useState } from 'react';

interface PinPadProperties {
  /**
  How many digits the PIN has.
  */
  length?: number;
  /**
  Called with the digits once the last one is typed; the pad then clears.
  */
  onComplete: (pin: string) => void;
  /**
  Shown under the dots: "That PIN is not right".
  */
  error?: string;
}

const digits = ['1', '2', '3', '4', '5', '6', '7', '8', '9'] as const;

/**
Big number keys for a parent PIN. Mantine's PinInput shows how many digits are typed, never the digits; the keys are the only way in, so no keyboard pops up on the wall.
*/
export function PinPad({ length = 4, onComplete, error }: PinPadProperties) {
  const [typed, setTyped] = useState('');
  const press = (digit: string) => {
    const next = typed + digit;
    if (next.length >= length) {
      setTyped('');
      onComplete(next);
    } else {
      setTyped(next);
    }
  };
  return (
    <Stack gap="md" align="center">
      <PinInput
        length={length}
        value={typed}
        mask
        readOnly
        type="number"
        size="lg"
        aria-label="PIN"
        tabIndex={-1}
      />
      <VisuallyHidden role="status">{`${typed.length} of ${length} digits typed`}</VisuallyHidden>
      {error ? (
        <Text c="coral" fw={700} role="alert">
          {error}
        </Text>
      ) : null}
      <SimpleGrid cols={3} spacing="sm">
        {digits.map((digit) => (
          <Button
            key={digit}
            variant="default"
            size="lg"
            onClick={() => {
              press(digit);
            }}
          >
            {digit}
          </Button>
        ))}
        <Box />
        <Button
          variant="default"
          size="lg"
          onClick={() => {
            press('0');
          }}
        >
          0
        </Button>
        <Button
          variant="subtle"
          size="lg"
          aria-label="Delete"
          onClick={() => {
            setTyped(typed.slice(0, -1));
          }}
        >
          <IconBackspace aria-hidden />
        </Button>
      </SimpleGrid>
    </Stack>
  );
}

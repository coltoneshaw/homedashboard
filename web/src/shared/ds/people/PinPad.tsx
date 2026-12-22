import { Box, PinInput, SimpleGrid, Stack, VisuallyHidden } from '@mantine/core';
import { IconBackspace } from '@tabler/icons-react';
import { useState } from 'react';
import { Icon } from '../base/Icon';
import { Button } from '../base/Button';
import { Text } from '../base/Text';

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
  /**
  True while a try is being checked: the keys are off and no digit is taken.
  */
  isBusy?: boolean;
}

const digits = ['1', '2', '3', '4', '5', '6', '7', '8', '9'] as const;

/**
Big number keys for a parent PIN. Mantine's PinInput shows how many digits are typed, never the digits; the keys are the only way in, so no keyboard pops up on the wall.
*/
export function PinPad({ length = 4, onComplete, error, isBusy = false }: PinPadProperties) {
  const [typed, setTyped] = useState('');
  const press = (digit: string) => {
    if (isBusy) return;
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
        <Text tone="attention" kind="strong" role="alert">
          {error}
        </Text>
      ) : null}
      <SimpleGrid cols={3} spacing="sm">
        {digits.map((digit) => (
          <Button
            key={digit}
            kind="quiet"
            size="lg"
            disabled={isBusy}
            onClick={() => {
              press(digit);
            }}
          >
            {digit}
          </Button>
        ))}
        <Box />
        <Button
          kind="quiet"
          size="lg"
          disabled={isBusy}
          onClick={() => {
            press('0');
          }}
        >
          0
        </Button>
        <Button
          kind="bare"
          size="lg"
          aria-label="Delete"
          disabled={isBusy}
          onClick={() => {
            setTyped(typed.slice(0, -1));
          }}
        >
          <Icon of={IconBackspace} />
        </Button>
      </SimpleGrid>
    </Stack>
  );
}

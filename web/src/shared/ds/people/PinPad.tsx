import { Box, Group, SimpleGrid, Stack, VisuallyHidden } from '@mantine/core';
import { useWindowEvent } from '@mantine/hooks';
import { IconBackspace } from '@tabler/icons-react';
import { useRef, useState } from 'react';
import { Icon } from '../base/Icon';
import { Button } from '../base/Button';
import { Text } from '../base/Text';

interface PinPadProperties {
  /**
  Called with the digits on OK, on Enter or at the eighth digit; the pad then clears.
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
The most digits a PIN has: the pad sends itself there.
*/
const MOST = 8;

/**
Whether a key pressed at `target` is meant for the pad: nothing has the focus, or something in the pad or its dialog that takes no text.
*/
function isForPad(pad: HTMLElement | null, target: EventTarget | null) {
  if (target === document.body) return true;
  if (!pad || !(target instanceof HTMLElement)) return false;
  const around = pad.closest('[role="dialog"]') ?? pad;
  return around.contains(target) && !target.matches('input, textarea, select, [contenteditable]');
}

/**
Big number keys for a PIN. A dot stands for each digit typed, never the digit, and nothing says how many are expected: a person's PIN is 4 to 8 digits, and how long it is stays with them. The pad has no text field, so no keyboard pops up on the wall; a real keyboard's digits, Backspace and Enter work.
*/
export function PinPad({ onComplete, error, isBusy = false }: PinPadProperties) {
  const [typed, setTyped] = useState('');
  const pad = useRef<HTMLDivElement>(null);
  const send = (pin: string) => {
    setTyped('');
    onComplete(pin);
  };
  const press = (digit: string) => {
    const next = typed + digit;
    if (next.length >= MOST) send(next);
    else setTyped(next);
  };
  useWindowEvent('keydown', (event) => {
    const isShortcut = event.ctrlKey || event.metaKey || event.altKey;
    if (isBusy || isShortcut || !isForPad(pad.current, event.target)) return;
    if (/^\d$/.test(event.key)) {
      if (!event.repeat) press(event.key);
    } else if (event.key === 'Backspace') {
      setTyped(typed.slice(0, -1));
    } else if (typed !== '' && event.key === 'Enter') {
      // The key that has the focus would be pressed as well.
      event.preventDefault();
      send(typed);
    }
  });
  return (
    <Stack ref={pad} gap="md" align="center">
      <Group gap="sm" justify="center" wrap="nowrap" h="xl" aria-hidden>
        {Array.from(typed, (_, at) => (
          <Box
            key={at}
            data-testid="pin-dot"
            w="lg"
            h="lg"
            bdrs="50%"
            bg="var(--mantine-color-text)"
          />
        ))}
      </Group>
      <VisuallyHidden role="status">
        {`${String(typed.length)} ${typed.length === 1 ? 'digit' : 'digits'} typed`}
      </VisuallyHidden>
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
        <Box style={{ gridColumn: '1 / -1' }}>
          <Button
            size="lg"
            fullWidth
            disabled={typed === '' || isBusy}
            onClick={() => {
              send(typed);
            }}
          >
            OK
          </Button>
        </Box>
      </SimpleGrid>
    </Stack>
  );
}

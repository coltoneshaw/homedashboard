import { NumberInput } from '@mantine/core';
import type { NumberInputHandlers, NumberInputProps } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { useRef } from 'react';
import { useIsTouch } from '../internal/useIsTouch';
import { IconButton } from './IconButton';

/**
A number box. With a mouse it keeps Mantine's small stacked steppers; on a
touch screen and at the wall those are too small to press, so it draws two
touch-size buttons beside the field instead: fewer on the left, more on the
right. They are never hidden: a wall may have no keyboard.
*/
export function NumberField(properties: NumberInputProps) {
  const isTouch = useIsTouch();
  const handlers = useRef<NumberInputHandlers>(null);
  const isStepped =
    isTouch &&
    properties.hideControls !== true &&
    properties.rightSection === undefined &&
    properties.leftSection === undefined &&
    properties.disabled !== true &&
    properties.readOnly !== true;
  if (!isStepped) return <NumberInput {...properties} />;
  return (
    <NumberInput
      {...properties}
      handlersRef={handlers}
      hideControls
      leftSection={
        <IconButton
          kind="ghost"
          label="Fewer"
          icon={IconMinus}
          isTouchSized
          onClick={() => {
            handlers.current?.decrement();
          }}
        />
      }
      rightSection={
        <IconButton
          kind="ghost"
          label="More"
          icon={IconPlus}
          isTouchSized
          onClick={() => {
            handlers.current?.increment();
          }}
        />
      }
      leftSectionWidth="var(--wall-touch)"
      rightSectionWidth="var(--wall-touch)"
      styles={{ input: { textAlign: 'center' } }}
    />
  );
}

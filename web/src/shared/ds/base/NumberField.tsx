import { NumberInput } from '@mantine/core';
import type { NumberInputHandlers, NumberInputProps } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { useRef } from 'react';
import { useIsTouch } from '../internal/useIsTouch';
import { IconButton } from './IconButton';

/**
What a screen may not choose: the look is the theme's, so a number box has
no variant, color, weight, size, radius or styles of its own, and no
sections it draws itself.
*/
type NumberFieldProperties = Omit<
  NumberInputProps,
  | 'variant'
  | 'color'
  | 'c'
  | 'bg'
  | 'fw'
  | 'fz'
  | 'ff'
  | 'size'
  | 'radius'
  | 'styles'
  | 'classNames'
  | 'className'
  | 'style'
  | 'unstyled'
  | 'handlersRef'
  | 'leftSection'
  | 'leftSectionWidth'
  | 'rightSectionWidth'
>;

/**
The width of the box with its two buttons: the room asked for, plus theirs.
*/
function roomFor(w: string | number) {
  return `calc(${typeof w === 'number' ? `${String(w)}px` : w} + 2 * var(--wall-touch))`;
}

/**
A number box. With a mouse it keeps Mantine's small stacked steppers; on a
touch screen and at the wall those are too small to press, so it draws two
touch-size buttons beside the field instead: fewer on the left, more on the
right. They are never hidden: a wall may have no keyboard. `min`, `max` and
`step` bound and size both kinds. A `w` is the room for the number: the two
buttons add their own. Without one the box keeps room for a few digits between
its buttons, and a blank one shows a dash, so the value is always seen.
*/
export function NumberField(properties: NumberFieldProperties) {
  const isTouch = useIsTouch();
  const handlers = useRef<NumberInputHandlers>(null);
  const isStepped =
    isTouch &&
    properties.hideControls !== true &&
    properties.rightSection === undefined &&
    properties.disabled !== true &&
    properties.readOnly !== true;
  if (!isStepped) return <NumberInput {...properties} />;
  const { w, ...rest } = properties;
  return (
    <NumberInput
      {...rest}
      {...(typeof w === 'string' || typeof w === 'number'
        ? { w: roomFor(w) }
        : { miw: roomFor('3ch') })}
      placeholder={properties.placeholder ?? '–'}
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

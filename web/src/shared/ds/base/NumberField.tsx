import { Group, NumberInput } from '@mantine/core';
import type { NumberInputHandlers, NumberInputProps } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { useRef } from 'react';
import { useIsTouch } from '../internal/useIsTouch';
import { IconButton } from './IconButton';
import { Text } from './Text';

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
> & {
  /**
  What the number counts ('lb', 'min'), written after it inside the box,
  before the button that adds one.
  */
  unit?: string;
};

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
right. They are never hidden: a wall may have no keyboard. A unit ('lb') sits
inside the box before More, and a box with one has the two buttons for a
mouse as well, since the unit takes the stacked steppers' place. `min`, `max` and
`step` bound and size both kinds. A `w` is the room for the number: the two
buttons add their own. Without one the box keeps room for a few digits between
its buttons, and a blank one shows a dash, so the value is always seen.
*/
export function NumberField({ unit, ...properties }: NumberFieldProperties) {
  const isTouch = useIsTouch();
  const handlers = useRef<NumberInputHandlers>(null);
  // A unit takes the place of the small stacked steppers, so a box with one
  // draws the two buttons for a mouse too.
  const isStepped =
    (isTouch || unit !== undefined) &&
    properties.hideControls !== true &&
    properties.rightSection === undefined &&
    properties.disabled !== true &&
    properties.readOnly !== true;
  const unitWords =
    unit === undefined ? null : (
      <Text size="sm" tone="quiet">
        {unit}
      </Text>
    );
  if (!isStepped) {
    return unit === undefined ? (
      <NumberInput {...properties} />
    ) : (
      <NumberInput
        {...properties}
        rightSection={unitWords}
        rightSectionWidth={`calc(${String(unit.length)}ch + var(--mantine-spacing-md))`}
        rightSectionPointerEvents="none"
      />
    );
  }
  const { w, ...rest } = properties;
  // As wide as its letters ('lb', 'min', 'km/h'), never touching the edge.
  const unitRoom = unit === undefined ? '' : `${String(unit.length)}ch + var(--mantine-spacing-xs)`;
  const withUnit = (room: string) => (unit === undefined ? room : `calc(${room} + ${unitRoom})`);
  return (
    <NumberInput
      {...rest}
      {...(typeof w === 'string' || typeof w === 'number'
        ? { w: withUnit(roomFor(w)) }
        : { miw: withUnit(roomFor('3ch')) })}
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
        <Group gap="xs" wrap="nowrap">
          {unitWords}
          <IconButton
            kind="ghost"
            label="More"
            icon={IconPlus}
            isTouchSized
            onClick={() => {
              handlers.current?.increment();
            }}
          />
        </Group>
      }
      leftSectionWidth="var(--wall-touch)"
      rightSectionWidth={withUnit('var(--wall-touch)')}
      styles={{ input: { textAlign: 'center' } }}
    />
  );
}

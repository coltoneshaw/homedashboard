import { createPolymorphicComponent, UnstyledButton } from '@mantine/core';
import type { UnstyledButtonProps as UnstyledButtonProperties } from '@mantine/core';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';

interface PressRowProperties extends UnstyledButtonProperties {
  /**
  Stays a button in a row of them: tall enough, its width and words its own.
  The default is a line of words, its words in the middle of the height.
  */
  isTall?: boolean;
}

function KindOfPressRow({ isTall = false, className, ...rest }: PressRowProperties) {
  return (
    <UnstyledButton
      className={[pick(press, isTall ? 'tall' : 'press'), className].filter(Boolean).join(' ')}
      {...rest}
    />
  );
}

/**
A row or a title that is pressed, with nothing else drawn: no color, no
border. It is as tall as a finger on a touch screen and at the wall
(`--press`, from the same rule as every other part) and a comfortable mouse
target elsewhere, so a module never writes that rule again. Give it the
router's link with `component={Link}` and `to`, or leave it a button.
*/
export const PressRow = createPolymorphicComponent<'button', PressRowProperties>(KindOfPressRow);

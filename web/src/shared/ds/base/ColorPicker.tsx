import { ColorSwatch, Group, Input, UnstyledButton } from '@mantine/core';
import { touchPx } from '../theme/tokens';
import type { LookColor } from '../theme/lookColors';
import classes from './Swatch.module.css';

const GAP = 8;

interface ColorPickerProperties {
  label: string;
  /**
  The colors that can be picked, each with its name. There is no way to type one.
  */
  colors: readonly LookColor[];
  value: string;
  onChange: (value: string) => void;
}

/**
One color out of a short, named list, as a row of round swatches to tap.
The list is the design system's (`lookColors`), so a parent cannot pick a
color the wall could not read.
*/
export function ColorPicker({ label, colors, value, onChange }: ColorPickerProperties) {
  const picked = colors.findIndex((color) => color.value === value);
  const move = (to: number) => {
    const color = colors[(to + colors.length) % colors.length];
    if (color) onChange(color.value);
  };
  return (
    <Input.Wrapper label={label}>
      <Group
        gap={0}
        mt="xs"
        role="radiogroup"
        aria-label={label}
        onKeyDown={(event) => {
          const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key];
          if (step === undefined) return;
          event.preventDefault();
          const to = Math.max(0, picked) + step;
          move(to);
          const next = (to + colors.length) % colors.length;
          event.currentTarget.querySelectorAll<HTMLElement>('[role="radio"]')[next]?.focus();
        }}
      >
        {colors.map((color, index) => {
          const isPicked = index === picked;
          return (
            <UnstyledButton
              key={color.value}
              type="button"
              role="radio"
              aria-checked={isPicked}
              aria-label={color.name}
              tabIndex={isPicked || (index === 0 && picked === -1) ? 0 : -1}
              className={classes['pick']}
              style={{ width: touchPx, height: touchPx }}
              onClick={() => {
                onChange(color.value);
              }}
            >
              <ColorSwatch color={color.value} size={touchPx - GAP} className={classes['dot']} />
            </UnstyledButton>
          );
        })}
      </Group>
    </Input.Wrapper>
  );
}

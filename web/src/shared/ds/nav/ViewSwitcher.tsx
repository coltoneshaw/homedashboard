import { SegmentedControl } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './nav.module.css';

interface ViewOption<Value extends string> {
  value: Value;
  label: string;
}

interface ViewSwitcherProperties<Value extends string> {
  /**
  What the switcher chooses, for a screen reader: "Calendar view".
  */
  label: string;
  /**
  The views, in the order they are drawn: Today, Week, Month.
  */
  options: readonly ViewOption<Value>[];
  /**
  The chosen view. It is the page's to hold (often in the address), not the part's.
  */
  value: Value;
  onChange: (value: Value) => void;
}

/**
One of a few views of the same page, chosen from a row of pills; the chosen
one is filled. Arrow keys move between them. It knows nothing of what the
views are: the page gives the options and the chosen value and draws the result.
*/
export function ViewSwitcher<Value extends string>({
  label,
  options,
  value,
  onChange,
}: ViewSwitcherProperties<Value>) {
  return (
    <SegmentedControl
      aria-label={label}
      className={pick(classes, 'switcher')}
      color="sun"
      radius="xl"
      data={options.map((option) => ({ value: option.value, label: option.label }))}
      value={value}
      onChange={(next) => {
        const chosen = options.find((option) => option.value === next);
        if (chosen) onChange(chosen.value);
      }}
    />
  );
}

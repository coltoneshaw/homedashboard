import type { CSSProperties } from 'react';

type Variables = Record<`--${string}`, string | number | undefined>;

/**
An inline `style` made of CSS custom properties, which React's types do not
know about. Undefined entries are left out.
*/
export function cssVariables(variables: Variables): CSSProperties {
  const style: Record<string, string | number> = {};
  for (const [name, value] of Object.entries(variables)) {
    if (value !== undefined) style[name] = value;
  }
  return style;
}

/**
The `--person` variable a component sets when it is given a person's colour.
Every `person` fill and tone reads it.
*/
export function personStyle(color: string | undefined): CSSProperties | undefined {
  return color === undefined ? undefined : cssVariables({ '--person': color });
}

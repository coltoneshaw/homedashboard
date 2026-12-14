import classes from './Star.module.css';
import { cssVariables } from './cssVariables';
import { cx } from './cx';

const TOKENS: Record<string, string> = {
  surface: 'var(--hd-surface)',
  accent: 'var(--hd-accent)',
};

interface StarProperties {
  /**
  Width and height in design pixels.
  */
  size: number;
  /**
  `dark` is a solid star. Anything else is an outlined star filled with that
  colour: `surface` for a star not earned yet, `accent` for the family's, or a
  person's colour as a CSS colour.
  */
  fill: string;
}

/**
A five-pointed star. Decorative: the number beside it carries the count.
*/
export function Star({ size, fill }: StarProperties) {
  const isSolid = fill === 'dark';
  return (
    <span
      aria-hidden="true"
      data-star={isSolid ? 'solid' : 'outlined'}
      className={cx(classes, 'root')}
      style={cssVariables({ '--star': size, '--star-fill': TOKENS[fill] ?? fill })}
    >
      {!isSolid && <span className={cx(classes, 'inner')} />}
    </span>
  );
}

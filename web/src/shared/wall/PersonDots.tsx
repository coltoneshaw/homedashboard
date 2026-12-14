import classes from './PersonDots.module.css';
import { cssVariables } from './cssVariables';
import { cx } from './cx';

interface PersonDotsProperties {
  /**
  One dot per colour, in order.
  */
  colors: string[];
  /**
  Adds the family dot, in the accent colour.
  */
  family?: boolean;
  /**
  Diameter in design pixels.
  */
  size?: number;
}

/**
Small outlined dots that say whose something is, where a face would not fit:
week strip lines, calendar lines, legends. The line beside them names the
event, so the dots are decorative to a screen reader.
*/
export function PersonDots({ colors, family = false, size = 14 }: PersonDotsProperties) {
  return (
    <span
      aria-hidden="true"
      className={cx(classes, 'root')}
      style={cssVariables({ '--dot': size })}
    >
      {colors.map((color, index) => (
        <span key={index} className={cx(classes, 'dot')} style={{ background: color }} />
      ))}
      {family && <span className={cx(classes, 'dot', 'family')} />}
    </span>
  );
}

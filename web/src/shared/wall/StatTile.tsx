import classes from './StatTile.module.css';
import { cx } from './cx';

interface StatTileProperties {
  /**
  The big figure: "18".
  */
  value: string | number;
  /**
  What it counts: "stars to spend".
  */
  caption: string;
  tone: 'accent' | 'surface' | 'dark';
}

/**
One big number with a caption under it.
*/
export function StatTile({ value, caption, tone }: StatTileProperties) {
  return (
    <div className={cx(classes, 'root', tone)}>
      <span className={cx(classes, 'value')}>{value}</span>
      <span className={cx(classes, 'caption')}>{caption}</span>
    </div>
  );
}

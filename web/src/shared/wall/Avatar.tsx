import { Link } from 'react-router';
import classes from './Avatar.module.css';
import { cssVariables } from './cssVariables';
import { cx } from './cx';

interface AvatarPerson {
  name: string;
  initial: string;
  color: string;
}

type AvatarProperties = (
  | { person: AvatarPerson; family?: never }
  | { family: true; person?: never }
) & {
  /**
  Diameter in design pixels.
  */
  size: number;
  /**
  `surface` is the white face on that person's own coloured card.
  */
  fill?: 'person' | 'surface';
  /**
  The double ring that says "this is you".
  */
  ring?: boolean;
  /**
  How many things are left; shown as a count on the shoulder. Zero shows nothing.
  */
  badge?: number | undefined;
  /**
  Makes the face a link.
  */
  to?: string | undefined;
};

/**
A person's face: their initial on their colour. `family` is the whole family,
"All" on the accent colour.
*/
export function Avatar(properties: AvatarProperties) {
  const { size, fill = 'person', ring = false, badge, to } = properties;
  const isFamily = properties.family === true;
  const name = isFamily ? 'Everyone' : properties.person.name;
  const shownBadge = badge !== undefined && badge > 0 ? badge : undefined;
  const label = shownBadge === undefined ? name : `${name}, ${shownBadge} left`;

  const face = (
    <>
      <span
        aria-hidden="true"
        className={cx(
          classes,
          'face',
          fill === 'surface' && 'onSurface',
          ring && 'ring',
          isFamily && 'family',
        )}
      >
        {isFamily ? 'All' : properties.person.initial}
      </span>
      {shownBadge !== undefined && (
        <span aria-hidden="true" className={cx(classes, 'badge')}>
          {shownBadge}
        </span>
      )}
    </>
  );
  const style = cssVariables({
    '--avatar-size': size,
    '--person': isFamily ? 'var(--hd-accent)' : properties.person.color,
  });

  if (to !== undefined) {
    return (
      <Link to={to} aria-label={label} className={cx(classes, 'root')} style={style}>
        {face}
      </Link>
    );
  }
  return (
    <span role="img" aria-label={label} className={cx(classes, 'root')} style={style}>
      {face}
    </span>
  );
}

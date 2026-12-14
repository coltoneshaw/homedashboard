import type { ReactNode } from 'react';
import classes from './CheckRow.module.css';
import { Icon } from './Icon';
import { cssVariables } from './cssVariables';
import { cx } from './cx';

const CHECK_SIZES = { sm: 20, md: 24, lg: 48 };

interface CheckRowProperties {
  /**
  `sm` on Today's cards, `md` for goal items and chores, `lg` for a kid's own jobs.
  */
  size: 'sm' | 'md' | 'lg';
  title: string;
  sub?: string | undefined;
  done: boolean;
  onToggle: () => void;
  /**
  Sits at the right: a cadence tag, a star price. Not interactive.
  */
  trailing?: ReactNode;
  /**
  The open circle's fill, such as the colour of whoever the job is for.
  */
  circleColor?: string | undefined;
  /**
  `kid` sets the small row's text larger.
  */
  textSize?: 'kid' | 'adult';
  /**
  What Read to me says: "{title}. For {name}."
  */
  say?: string | undefined;
  /**
  True while the tick is being saved; taps wait.
  */
  busy?: boolean;
}

/**
One thing to tick. The whole row is the target; done strikes the title
through and fills the circle.
*/
export function CheckRow({
  size,
  title,
  sub,
  done,
  onToggle,
  trailing,
  circleColor,
  textSize = 'adult',
  say,
  busy = false,
}: CheckRowProperties) {
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={done}
      aria-busy={busy}
      data-say={say}
      className={cx(
        classes,
        'root',
        size,
        done && 'done',
        busy && 'busy',
        textSize === 'kid' && 'kid',
      )}
      onClick={() => {
        if (!busy) onToggle();
      }}
    >
      <span className={cx(classes, 'circle')} style={cssVariables({ '--circle': circleColor })}>
        {done && <Icon name="check" size={CHECK_SIZES[size]} />}
      </span>
      <span className={cx(classes, 'text')}>
        <span className={cx(classes, 'title')}>{title}</span>
        {sub !== undefined && sub !== '' && <span className={cx(classes, 'sub')}>{sub}</span>}
      </span>
      {trailing !== undefined && trailing !== null && trailing !== false && (
        <span className={cx(classes, 'trailing')}>{trailing}</span>
      )}
    </button>
  );
}

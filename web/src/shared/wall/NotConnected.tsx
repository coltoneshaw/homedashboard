import { Block } from './Block';
import { Icon } from './Icon';
import classes from './NotConnected.module.css';
import { Pill } from './Pill';
import { cx } from './cx';

interface NotConnectedProperties {
  /**
  What will be here: "House".
  */
  title: string;
  /**
  What it will show, in a sentence or two.
  */
  body: string;
  /**
  What it is waiting for: "Home Assistant".
  */
  needs: string;
}

/**
An honest placeholder for a screen whose integration is not wired up yet: what
will be here and what it needs, never sample data dressed up as real.
*/
export function NotConnected({ title, body, needs }: NotConnectedProperties) {
  return (
    <Block fill="ground" className={cx(classes, 'root')}>
      <span className={cx(classes, 'lock')}>
        <Icon name="lock" size={48} />
      </span>
      <div className={cx(classes, 'text')}>
        <h2 className={cx(classes, 'title')}>{title}</h2>
        <p className={cx(classes, 'body')}>{body}</p>
        <div>
          <Pill tone="surface" size="md">
            Not connected yet · needs {needs}
          </Pill>
        </div>
      </div>
    </Block>
  );
}

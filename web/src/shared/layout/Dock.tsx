import { Link } from 'react-router';
import { usePeople } from '@/shared/people/usePeople';
import { useReadAloud } from '@/shared/read/useReadAloud';
import { QueryState } from '@/shared/ui/QueryState';
import { Avatar } from '@/shared/wall/Avatar';
import { Icon } from '@/shared/wall/Icon';
import { cx } from '@/shared/wall/cx';
import classes from './Dock.module.css';
import { type DockItem, dockItems } from './dockItems';

interface DockProperties {
  /**
  The area the screen belongs to.
  */
  active?: DockItem['key'] | undefined;
  /**
  Whose dashboard is open; that face is ringed.
  */
  me?: number | undefined;
  /**
  Called by the Talk to me button.
  */
  onTalk?: (() => void) | undefined;
}

/**
The bar along the bottom of every wall screen, low enough for the kids to
reach: where to go, Talk to me, Read to me, and everyone's face with how many
things each has left. Tapping a face opens that person's own dashboard, with
no PIN.
*/
export function Dock({ active, me, onTalk }: DockProperties) {
  const people = usePeople();
  const readAloud = useReadAloud();
  return (
    <nav aria-label="Wall" className={cx(classes, 'root')}>
      <div className={cx(classes, 'items')}>
        {dockItems.map((item) => (
          <Link
            key={item.key}
            to={item.to}
            aria-current={item.key === active ? 'page' : undefined}
            className={cx(classes, 'item', item.key === active && 'active')}
          >
            <Icon name={item.key} />
            {item.label}
          </Link>
        ))}
      </div>
      <div className={cx(classes, 'actions')}>
        <button type="button" className={cx(classes, 'action', 'talk')} onClick={onTalk}>
          <Icon name="mic" />
          <span className={cx(classes, 'actionLabel')}>Talk to me</span>
        </button>
        <button
          type="button"
          data-read-toggle=""
          aria-pressed={readAloud.on}
          disabled={!readAloud.available}
          className={cx(classes, 'action', readAloud.on && 'reading')}
          onClick={readAloud.toggle}
        >
          <Icon name="speak" />
          <span className={cx(classes, 'actionLabel')}>
            {readAloud.available ? 'Read to me' : 'This screen has no voice yet'}
          </span>
        </button>
      </div>
      <div className={cx(classes, 'faces')}>
        <QueryState query={people} variant="wall" errorTitle="Could not load the family">
          {(everyone) => (
            <>
              <span className={cx(classes, 'hint')}>Tap your face</span>
              {everyone.map((person) => (
                <Avatar
                  key={person.id}
                  person={person}
                  size={72}
                  badge={person.leftCount}
                  ring={person.id === me}
                  to={`/me/${person.id}`}
                />
              ))}
            </>
          )}
        </QueryState>
      </div>
    </nav>
  );
}

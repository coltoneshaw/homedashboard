import type { Todo } from '@/lib/wire';
import { usePeople } from '@/shared/people/usePeople';
import { CheckRow } from '@/shared/wall/CheckRow';
import { Pill } from '@/shared/wall/Pill';
import { cx } from '@/shared/wall/cx';
import classes from './TodoRow.module.css';
import { useToggleTodo } from './useToggleTodo';

/**
The blue the boards give "Monthly", to tell it from the accent "Weekly".
*/
const MONTHLY_BLUE = '#9ec9ff';

interface TodoRowProperties {
  todo: Todo;
  size: 'sm' | 'md' | 'lg';
  /**
  Names whose it is under the title and colours the circle, for a list of several people's.
  */
  showPerson?: boolean;
  /**
  Tags a chore Weekly or Monthly at the right.
  */
  showCadence?: boolean;
}

/**
A todo as a row to tick, whichever feature it comes from. Tapping it saves the
tick; when the server refuses (the stars it earned are already spent), its
sentence shows under the row.
*/
export function TodoRow({
  todo,
  size,
  showPerson = false,
  showCadence = false,
}: TodoRowProperties) {
  const people = usePeople();
  const toggle = useToggleTodo();
  const person = people.data?.find((candidate) => candidate.id === todo.personId);

  let cadence = null;
  if (showCadence && todo.cadence === 'weekly') {
    cadence = (
      <Pill tone="accent" size="md">
        Weekly
      </Pill>
    );
  } else if (showCadence && todo.cadence === 'monthly') {
    cadence = (
      <Pill tone="person" personColor={MONTHLY_BLUE} size="md">
        Monthly
      </Pill>
    );
  }

  return (
    <div className={cx(classes, 'root')}>
      <CheckRow
        size={size}
        title={todo.title}
        sub={showPerson ? person?.name : todo.note}
        // Shows the tap at once; the list catches up when it is asked for again.
        done={toggle.isPending ? toggle.variables.done : todo.done}
        busy={toggle.isPending}
        textSize={person?.role === 'kid' ? 'kid' : 'adult'}
        circleColor={showPerson ? person?.color : undefined}
        say={person === undefined ? todo.title : `${todo.title}. For ${person.name}.`}
        trailing={cadence}
        onToggle={() => {
          toggle.mutate({ todo, done: !todo.done });
        }}
      />
      {toggle.isError && (
        <p role="alert" className={cx(classes, 'refused')}>
          {toggle.error.message}
        </p>
      )}
    </div>
  );
}

import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './nav.module.css';

/**
Which period the page is showing, in a pill beside the switcher: "December
2026". The page words it; the part only draws it. It is announced politely
when it changes, so stepping forward is heard as well as seen.
*/
export function PeriodLabel({ children }: { children: string }) {
  return (
    <div className={pick(classes, 'label')} role="status">
      <Text kind="strong">{children}</Text>
    </div>
  );
}

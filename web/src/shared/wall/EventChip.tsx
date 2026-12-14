import classes from './EventChip.module.css';
import { personStyle } from './cssVariables';
import { cx } from './cx';

interface EventChipProperties {
  title: string;
  /**
  "3:00", "8:00 to 3:00".
  */
  timeLabel?: string | undefined;
  /**
  `person` is filled with that person's colour. `background` is the thin white
  outline for something that fills the day without needing anyone (school).
  `shared` is everyone's, in the accent colour, such as dinner.
  */
  variant: 'person' | 'background' | 'shared';
  personColor?: string | undefined;
}

/**
One event on a timeline or a calendar day. Its place and width are the
screen's business; this is the chip.
*/
export function EventChip({ title, timeLabel, variant, personColor }: EventChipProperties) {
  return (
    <span className={cx(classes, 'root', variant)} style={personStyle(personColor)}>
      <span className={cx(classes, 'title')}>{title}</span>
      {timeLabel !== undefined && timeLabel !== '' && (
        <span className={cx(classes, 'time')}>{timeLabel}</span>
      )}
    </span>
  );
}

import classes from './NoteTag.module.css';
import { cx } from './cx';

interface NoteTagProperties {
  text: string;
  /**
  Coral: this needs doing ahead of time.
  */
  attention?: boolean;
}

/**
A small square-cornered note under a dinner: "30 minutes" in a quiet grey,
"Start by 9 am" in coral.
*/
export function NoteTag({ text, attention = false }: NoteTagProperties) {
  return <span className={cx(classes, 'root', attention && 'attention')}>{text}</span>;
}

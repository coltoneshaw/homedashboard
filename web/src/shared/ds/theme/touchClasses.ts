import { pick } from '../internal/pick';
import classes from './components/Touch.module.css';

/**
The class names that make Button, ActionIcon and Switch a finger's size on a
touch screen and at the wall (Touch.module.css). Both themes use them.
*/
export const touchClasses = {
  button: { root: pick(classes, 'button') },
  actionIcon: { root: pick(classes, 'icon') },
  input: { input: pick(classes, 'input') },
  pill: { remove: pick(classes, 'pillRemove') },
  switch: { body: pick(classes, 'switchBody') },
} as const;

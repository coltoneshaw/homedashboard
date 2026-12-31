import { pick } from '../internal/pick';
import classes from './components/Touch.module.css';

/**
The class names that make Button, ActionIcon, Switch, Checkbox, a select's rows and a menu's items a finger's size on a
touch screen and at the wall (Touch.module.css). Both themes use them.
*/
export const touchClasses = {
  button: { root: pick(classes, 'button') },
  actionIcon: { root: pick(classes, 'icon') },
  input: { input: pick(classes, 'input') },
  combobox: { option: pick(classes, 'option') },
  modal: { close: pick(classes, 'modalClose') },
  pill: { remove: pick(classes, 'pillRemove') },
  switch: { body: pick(classes, 'switchBody') },
  checkbox: { label: pick(classes, 'checkboxLabel') },
  menu: { item: pick(classes, 'menuItem') },
} as const;

/**
What a dialog's close X says to a screen reader, in both themes.
*/
export const CLOSE_LABEL = 'Close';

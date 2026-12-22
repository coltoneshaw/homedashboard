import { pick } from '@/shared/ds';
import classes from './MealsSizes.module.css';

/**
The sheet's class names, joined: `css('cut', 'two')`.
*/
export const css = (...names: readonly string[]) =>
  names.map((name) => pick(classes, name)).join(' ');

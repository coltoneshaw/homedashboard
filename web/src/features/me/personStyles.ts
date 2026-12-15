import classes from './PersonPage.module.css';

/**
More goals than this and they sit two across in a wider column.
*/
export const MANY_GOALS = 3;

/**
One class name from the person dashboard's CSS module. A name the module
does not have is a typo, so it throws instead of rendering unstyled.
*/
export function pick(name: 'huge' | 'fit' | 'columns' | 'column' | 'share' | 'goals'): string {
  const className = classes[name];
  if (className === undefined) throw new Error(`CSS module has no class "${name}"`);
  return className;
}

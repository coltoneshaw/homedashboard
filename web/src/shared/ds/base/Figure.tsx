import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './Figure.module.css';
import { useIsNumbersHidden } from './numbersHidden';

type FigureProperties =
  | {
      /**
      The figure as it reads, already in words: "1,250", "42%", "3 of 5".
      */
      value: string;
      children?: never;
    }
  | { value?: never; children: string };

/**
An amount or a count on a screen: `<Figure value="1,250" />` or
`<Figure>{text}</Figure>`. When the screen's numbers are hidden (the eye at
the top of the wall) it draws a mark as wide as the text was, named
"Hidden", and the text is not in the page. That is how the screen looks to
someone in the room, not a protection: the number is still in the browser.
*/
export function Figure(properties: FigureProperties) {
  const isHidden = useIsNumbersHidden();
  const text = properties.value ?? properties.children;
  if (!isHidden) return <span className={pick(classes, 'figure')}>{text}</span>;
  return (
    <Box
      component="span"
      role="img"
      aria-label="Hidden"
      className={pick(classes, 'mark')}
      __vars={{ '--figure-width': `${String(text.length)}ch` }}
    />
  );
}

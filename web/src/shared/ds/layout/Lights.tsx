import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './Lights.module.css';

const bulbs = Array.from({ length: 24 }, (_, index) => index);

/**
A string of lights across the top of the header: the Christmas preset's decoration.
*/
export function Lights() {
  return (
    <Box className={pick(classes, 'string')} aria-hidden>
      {bulbs.map((bulb) => (
        <Box key={bulb} className={pick(classes, 'bulb')} />
      ))}
    </Box>
  );
}

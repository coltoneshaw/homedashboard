import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './Segments.module.css';

interface SegmentsProperties {
  total: number;
  filled: number;
  /**
  What the boxes count, for screen readers: "Read 20 books".
  */
  label: string;
  /**
  Fill color; the default is the primary color.
  */
  color?: string;
  /**
  How thick the boxes are. `xl` is the foot of a tile that fills the wall.
  */
  size?: 'sm' | 'md' | 'lg' | 'xl';
}

/**
Progress as boxes to fill: one box per book, run or week.
*/
export function Segments({ total, filled, label, color, size = 'md' }: SegmentsProperties) {
  const cells = Array.from({ length: total }, (_, index) => index < filled);
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={`${label}: ${filled} of ${total}`}
      data-size={size}
      __vars={color ? { '--segments-fill': color } : {}}
    >
      {cells.map((isFilled, index) => (
        // Cells have no identity but their position.
        <Box key={index} className={pick(classes, 'cell')} data-filled={isFilled || undefined} />
      ))}
    </Box>
  );
}

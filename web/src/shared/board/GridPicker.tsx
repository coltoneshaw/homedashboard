import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Button, Dialog, pick, Text } from '@/shared/ds';
import { gridLimits } from './boardStore';
import type { BoardGrid } from './boardStore';
import classes from './GridPicker.module.css';

interface GridPickerProperties {
  isOpen: boolean;
  onClose: () => void;
  /**
  The grid the board is on now, when it is on one.
  */
  grid?: BoardGrid;
  /**
  Called with the grid chosen, or with nothing for a board on no grid.
  */
  onChange: (grid?: BoardGrid) => void;
}

const { across, down } = gridLimits;
const columns = Array.from({ length: across.max }, (_, index) => index + 1);
const rows = Array.from({ length: down.max }, (_, index) => index + 1);

// The grid a cell of the matrix stands for: never smaller than a board can be.
function gridAt(column: number, row: number): BoardGrid {
  return { across: Math.max(column, across.min), down: Math.max(row, down.min) };
}

function gridOf(element: EventTarget | null): BoardGrid | undefined {
  const cell = element instanceof Element ? element.closest<HTMLElement>('[data-column]') : null;
  return cell ? gridAt(Number(cell.dataset['column']), Number(cell.dataset['row'])) : undefined;
}

/**
How big a board's grid of squares is, chosen on a small picture of it: drag
or tap to the corner the grid should reach, and that many squares across
and down fill the screen. Fewer squares are bigger ones, and every tile is
drawn bigger to suit.
*/
export function GridPicker({ isOpen, onClose, grid, onChange }: GridPickerProperties) {
  const [reach, setReach] = useState<BoardGrid>();
  const [isDragging, setIsDragging] = useState(false);
  const shown = reach ?? grid;
  const choose = (next?: BoardGrid) => {
    setReach(undefined);
    setIsDragging(false);
    onChange(next);
    onClose();
  };
  return (
    <Dialog opened={isOpen} onClose={onClose} title="Size of the grid" size="auto" centered>
      <Stack gap="md" align="center">
        <Text tone="quiet">
          {shown
            ? `${shown.across} across, ${shown.down} down`
            : 'No grid: the rows share the screen'}
        </Text>
        <Box
          className={pick(classes, 'matrix')}
          role="group"
          aria-label="How many squares"
          onPointerDown={(event) => {
            setIsDragging(true);
            setReach(gridOf(event.target));
          }}
          onPointerMove={(event) => {
            // A finger's moves all go to the square it went down on, so the
            // square under it now is looked up from where it is.
            setReach(
              isDragging
                ? (gridOf(document.elementFromPoint(event.clientX, event.clientY)) ?? reach)
                : gridOf(event.target),
            );
          }}
          onPointerUp={() => {
            if (isDragging && reach) choose(reach);
          }}
          onPointerLeave={() => {
            if (!isDragging) setReach(undefined);
          }}
        >
          {rows.flatMap((row) =>
            columns.map((column) => {
              const here = gridAt(column, row);
              const isIn = shown !== undefined && column <= shown.across && row <= shown.down;
              return (
                <Box
                  key={`${column}x${row}`}
                  component="button"
                  type="button"
                  className={pick(classes, 'cell')}
                  data-column={column}
                  data-row={row}
                  mod={{ in: isIn }}
                  aria-label={`${here.across} across, ${here.down} down`}
                  aria-pressed={grid?.across === here.across && grid.down === here.down}
                  onClick={(event) => {
                    // A finger or a mouse has already chosen on letting go; this is the keyboard.
                    if (event.detail === 0) choose(here);
                  }}
                />
              );
            }),
          )}
        </Box>
        <Group gap="sm">
          <Button
            kind="quiet"
            onClick={() => {
              choose();
            }}
          >
            No grid
          </Button>
          <Button kind="quiet" onClick={onClose}>
            Cancel
          </Button>
        </Group>
      </Stack>
    </Dialog>
  );
}

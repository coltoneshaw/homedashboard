import { Stack } from '@mantine/core';
import { Children } from 'react';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './RowList.module.css';

interface RowListProperties {
  /**
  What the list is, for a screen reader: "Budget by category".
  */
  label: string;
  /**
  How many rows there are in all, when only some are drawn. The rest
  become "And N more".
  */
  total?: number;
  /**
  The ListRows that fit.
  */
  children: ReactNode;
  /**
  Spread the rows over the tile's height instead of packing them at the top.
  */
  isSpread?: boolean;
  /**
  A rule between the rows.
  */
  isRuled?: boolean;
}

/**
The list in a list tile, and "And N more" under it when rows were left out.
Pass the rows that fit (see rowsForSize) and the full count as `total`.
*/
export function RowList({
  label,
  total,
  children,
  isSpread = false,
  isRuled = false,
}: RowListProperties) {
  const hidden = total === undefined ? 0 : total - Children.toArray(children).length;
  return (
    <>
      <Stack
        gap="xs"
        role="list"
        miw={0}
        aria-label={label}
        {...(isRuled ? { className: pick(classes, 'ruled') } : {})}
        {...(isSpread ? { flex: 1, justify: 'space-between' } : {})}
      >
        {children}
      </Stack>
      {hidden > 0 ? (
        <Text size="sm" tone="quiet" truncate="end" flex="none">{`And ${hidden} more`}</Text>
      ) : null}
    </>
  );
}

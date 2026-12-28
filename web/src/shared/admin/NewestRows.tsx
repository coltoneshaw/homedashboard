import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { Button } from '@/shared/ds';

interface NewestRowsProperties<Row> {
  /**
  Every row, newest first, as the server sent them.
  */
  rows: readonly Row[];
  /**
  How many to show before Show all.
  */
  count?: number;
  /**
  Draws the rows to show.
  */
  children: (shown: readonly Row[]) => ReactNode;
}

/**
A history in Admin: the newest rows, ten by default, and Show all for the rest.
*/
export function NewestRows<Row>({ rows, count = 10, children }: NewestRowsProperties<Row>) {
  const [isAll, setAll] = useState(false);
  const isCut = !isAll && rows.length > count;
  return (
    <Stack gap="xs">
      {children(isCut ? rows.slice(0, count) : rows)}
      {isCut ? (
        <Group>
          <Button
            kind="soft"
            onClick={() => {
              setAll(true);
            }}
          >
            Show all
          </Button>
        </Group>
      ) : null}
    </Stack>
  );
}

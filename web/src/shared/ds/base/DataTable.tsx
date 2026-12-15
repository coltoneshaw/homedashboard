import { Group, Table } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text } from './Text';

interface DataColumn<Row> {
  header: string;
  cell: (row: Row, index: number) => ReactNode;
  /**
  The column that names the row; read out as its heading.
  */
  isRowHeader?: boolean;
}

interface DataTableProperties<Row> {
  columns: readonly DataColumn<Row>[];
  rows: readonly Row[];
  rowKey: (row: Row) => string | number;
  /**
  Narrower than this it scrolls sideways instead of squashing.
  */
  minWidth: number;
  /**
  The buttons at the end of a row.
  */
  actions?: (row: Row, index: number) => ReactNode;
  /**
  What to say when there are no rows. Left out, an empty table is just empty.
  */
  empty?: string;
  /**
  Plain rows, for a table that is read rather than worked in.
  */
  isPlain?: boolean;
  /**
  Rows light up under the pointer: each row is something to act on.
  */
  isHoverable?: boolean;
  /**
  Close rows, for a long list that is scanned: a log.
  */
  isDense?: boolean;
  /**
  Makes each row something to open, by a press or by Enter on it.
  */
  onOpen?: (row: Row) => void;
  /**
  The row that is open now, by its key.
  */
  openKey?: string | number | undefined;
}

/**
Rows of the same kind of thing, with a heading per column. Columns say what
to show; the table decides how it looks and scrolls on a narrow screen.
*/
export function DataTable<Row>({
  columns,
  rows,
  rowKey,
  minWidth,
  actions,
  empty,
  isPlain = false,
  isHoverable = false,
  isDense = false,
  onOpen,
  openKey,
}: DataTableProperties<Row>) {
  return (
    <Table.ScrollContainer minWidth={minWidth}>
      <Table
        verticalSpacing={isDense ? 6 : 'sm'}
        striped={!isPlain}
        highlightOnHover={isHoverable || onOpen !== undefined}
      >
        <Table.Thead>
          <Table.Tr>
            {columns.map((column) => (
              <Table.Th key={column.header}>{column.header}</Table.Th>
            ))}
            {actions ? <Table.Th aria-label="Actions" /> : null}
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {empty !== undefined && rows.length === 0 ? (
            <Table.Tr>
              <Table.Td colSpan={columns.length + (actions ? 1 : 0)}>
                <Text tone="quiet">{empty}</Text>
              </Table.Td>
            </Table.Tr>
          ) : null}
          {rows.map((row, index) => (
            <Table.Tr
              key={rowKey(row)}
              {...(onOpen && {
                tabIndex: 0,
                style: { cursor: 'pointer' },
                'aria-selected': rowKey(row) === openKey,
                onClick: () => {
                  onOpen(row);
                },
                onKeyDown: (event) => {
                  if (event.key === 'Enter' && event.target === event.currentTarget) onOpen(row);
                },
              })}
            >
              {columns.map((column) =>
                column.isRowHeader ? (
                  <Table.Th key={column.header} scope="row">
                    {column.cell(row, index)}
                  </Table.Th>
                ) : (
                  <Table.Td key={column.header}>{column.cell(row, index)}</Table.Td>
                ),
              )}
              {actions ? (
                <Table.Td>
                  <Group gap="xs" justify="flex-end" wrap="nowrap">
                    {actions(row, index)}
                  </Group>
                </Table.Td>
              ) : null}
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Table.ScrollContainer>
  );
}

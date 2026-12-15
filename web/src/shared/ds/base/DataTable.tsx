import { Checkbox, Group, Popover, Stack, Table } from '@mantine/core';
import { useLocalStorage } from '@mantine/hooks';
import type { ReactNode } from 'react';
import { Button } from './Button';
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
  /**
  A name for this table, lower-case. Given one, whoever is reading can
  choose which columns show and in what order, and it is remembered.
  */
  name?: string;
}

interface Arrangement {
  /**
  The headers in the order chosen. One not named comes after, as declared.
  */
  order: string[];
  hidden: string[];
}

const asDeclared: Arrangement = { order: [], hidden: [] };

/**
The columns in the order someone chose, the hidden ones included.
*/
function arranged<Row>(columns: readonly DataColumn<Row>[], { order }: Arrangement) {
  const place = (column: DataColumn<Row>) => {
    const chosen = order.indexOf(column.header);
    return chosen === -1 ? order.length + columns.indexOf(column) : chosen;
  };
  return columns.toSorted((a, b) => place(a) - place(b));
}

/**
The button over a table that opens the list of its columns: tick the ones to
show, move one earlier or later.
*/
function ColumnChooser<Row>({
  columns,
  arrangement,
  onArrange,
}: {
  columns: readonly DataColumn<Row>[];
  arrangement: Arrangement;
  onArrange: (next: Arrangement) => void;
}) {
  const inOrder = arranged(columns, arrangement).map((column) => column.header);
  const move = (header: string, by: number) => {
    const from = inOrder.indexOf(header);
    const order = inOrder.filter((each) => each !== header);
    order.splice(from + by, 0, header);
    onArrange({ ...arrangement, order });
  };
  return (
    <Popover position="bottom-end" shadow="md" withArrow>
      <Popover.Target>
        <Button kind="quiet" size="xs">
          Columns
        </Button>
      </Popover.Target>
      <Popover.Dropdown>
        <Stack gap="xs" role="group" aria-label="Columns">
          {inOrder.map((header, index) => (
            <Group key={header} gap="xs" wrap="nowrap" justify="space-between">
              <Checkbox
                label={header}
                checked={!arrangement.hidden.includes(header)}
                onChange={(event) => {
                  const hidden = arrangement.hidden.filter((each) => each !== header);
                  onArrange({
                    ...arrangement,
                    hidden: event.currentTarget.checked ? hidden : [...hidden, header],
                  });
                }}
              />
              <Group gap="xs" wrap="nowrap">
                <Button
                  kind="bare"
                  size="compact-xs"
                  aria-label={`Move ${header} earlier`}
                  disabled={index === 0}
                  onClick={() => {
                    move(header, -1);
                  }}
                >
                  ←
                </Button>
                <Button
                  kind="bare"
                  size="compact-xs"
                  aria-label={`Move ${header} later`}
                  disabled={index === inOrder.length - 1}
                  onClick={() => {
                    move(header, 1);
                  }}
                >
                  →
                </Button>
              </Group>
            </Group>
          ))}
          <Button
            kind="bare"
            size="xs"
            onClick={() => {
              onArrange(asDeclared);
            }}
          >
            Put them back
          </Button>
        </Stack>
      </Popover.Dropdown>
    </Popover>
  );
}

/**
Rows of the same kind of thing, with a heading per column. Columns say what
to show; the table decides how it looks and scrolls on a narrow screen.
*/
export function DataTable<Row>({
  columns: declared,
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
  name,
}: DataTableProperties<Row>) {
  const [arrangement, setArrangement] = useLocalStorage<Arrangement>({
    key: `table:${name ?? ''}`,
    defaultValue: asDeclared,
  });
  const columns =
    name === undefined
      ? declared
      : arranged(declared, arrangement).filter(
          (column) => !arrangement.hidden.includes(column.header),
        );
  const table = (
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
  if (name === undefined) return table;
  return (
    <Stack gap="xs">
      <Group justify="flex-end">
        <ColumnChooser columns={declared} arrangement={arrangement} onArrange={setArrangement} />
      </Group>
      {table}
    </Stack>
  );
}

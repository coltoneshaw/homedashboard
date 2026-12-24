import { Box, Group, Menu, Stack, Table } from '@mantine/core';
import { useElementSize, useLocalStorage } from '@mantine/hooks';
import { useId } from 'react';
import type { KeyboardEvent, ReactNode } from 'react';
import { Button } from './Button';
import { Panel } from './Panel';
import { Text } from './Text';
import classes from './DataTable.module.css';

interface DataColumn<Row> {
  header: string;
  cell: (row: Row, index: number) => ReactNode;
  /**
  The column that names the row; read out as its heading.
  */
  isRowHeader?: boolean;
  /**
  Left out of a table the reader can choose columns in, until they ask.
  */
  isHiddenAtFirst?: boolean;
}

interface DataTableProperties<Row> {
  columns: readonly DataColumn<Row>[];
  rows: readonly Row[];
  rowKey: (row: Row) => string | number;
  /**
  The width the columns need. Where the table itself (not the window) has
  less room than this, each row is a card instead: the first column names
  it, the others sit beneath with their headings, in column order, and the
  actions run along the bottom, all inside the screen. A list of cards with
  each row named, so a screen reader reads the same rows.
  */
  minWidth: number;
  /**
  Scrolls inside its own panel instead of becoming cards, with the first
  column kept in view: for a dense table read across its columns, a log.
  */
  isScrolling?: boolean;
  /**
  What a scrolling table is called to a screen reader, so the box that
  scrolls can be reached and named from the keyboard.
  */
  label?: string;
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
  choose which columns show, and it is remembered.
  */
  name?: string;
  /**
  What sits over the table on the same line as the column chooser: its
  filters.
  */
  toolbar?: ReactNode;
}

/**
A row that presses like a button: Enter and Space on the row itself, not on a
control inside it. Space is kept from scrolling the page.
*/
function pressed(open: () => void) {
  return (event: KeyboardEvent<HTMLElement>) => {
    if ((event.key !== 'Enter' && event.key !== ' ') || event.target !== event.currentTarget)
      return;
    event.preventDefault();
    open();
  };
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
  isScrolling = false,
  label,
  actions,
  empty,
  isPlain = false,
  isHoverable = false,
  isDense = false,
  onOpen,
  openKey,
  name,
  toolbar,
}: DataTableProperties<Row>) {
  const [chosen, setChosen] = useLocalStorage<string[] | null>({
    key: `table-columns:${name ?? ''}`,
    defaultValue: null,
  });
  const shown =
    chosen ?? declared.filter((column) => !column.isHiddenAtFirst).map((column) => column.header);
  const columns =
    name === undefined ? declared : declared.filter((column) => shown.includes(column.header));
  const { ref, width } = useElementSize();
  // Width is 0 until it is measured: draw the table then, never a flash of cards.
  const isNarrow = !isScrolling && width > 0 && width < minWidth;
  const [first] = columns;
  const uid = useId();
  const nameAt = columns.find((column) => column.isRowHeader) ?? first;
  const rest = columns.filter((column) => column !== nameAt);
  const cards = (
    <Stack gap="sm">
      {empty !== undefined && rows.length === 0 ? <Text tone="quiet">{empty}</Text> : null}
      <Stack gap="sm" role={rows.length > 0 ? 'list' : undefined}>
        {rows.map((row, index) => {
          const titleId = `${uid}-${String(rowKey(row))}`;
          return (
            <Panel
              key={rowKey(row)}
              kind="outlined"
              p="sm"
              role="listitem"
              aria-labelledby={titleId}
              {...(onOpen && {
                tabIndex: 0,
                style: { cursor: 'pointer' },
                'aria-current': rowKey(row) === openKey,
                onClick: () => {
                  onOpen(row);
                },
                onKeyDown: pressed(() => {
                  onOpen(row);
                }),
              })}
            >
              <Stack gap="xs">
                {nameAt ? <div id={titleId}>{nameAt.cell(row, index)}</div> : null}
                <Stack gap="xs" component="dl" m={0}>
                  {rest.map((column) => (
                    <Group key={column.header} gap="xs" wrap="wrap">
                      <Text size="sm" tone="quiet" component="dt">
                        {column.header}
                      </Text>
                      <Text size="sm" component="dd" m={0} className={classes['value']}>
                        {column.cell(row, index)}
                      </Text>
                    </Group>
                  ))}
                </Stack>
                {actions ? (
                  <Group gap="md" wrap="wrap" className={classes['cardActions']}>
                    {actions(row, index)}
                  </Group>
                ) : null}
              </Stack>
            </Panel>
          );
        })}
      </Stack>
    </Stack>
  );
  const table = isNarrow ? (
    cards
  ) : (
    <Table.ScrollContainer
      minWidth={minWidth}
      {...(isScrolling && {
        scrollAreaProps: {
          viewportProps: { tabIndex: 0, role: 'region', 'aria-label': label ?? name ?? 'Table' },
        },
      })}
    >
      <Table
        className={isScrolling ? classes['keepFirst'] : undefined}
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
                'aria-current': rowKey(row) === openKey,
                onClick: () => {
                  onOpen(row);
                },
                onKeyDown: pressed(() => {
                  onOpen(row);
                }),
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
  // Unmeasured, the table is drawn but not shown: no flash of a table before the cards.
  const measured = (
    <Box ref={ref} className={width === 0 ? classes['unmeasured'] : undefined}>
      {table}
    </Box>
  );
  if (name === undefined) return measured;
  return (
    <Stack gap="xs">
      <Group justify="space-between" align="flex-end" wrap="wrap">
        {toolbar ?? <span />}
        <Menu closeOnItemClick={false} position="bottom-end" shadow="md">
          <Menu.Target>
            <Button kind="quiet" style={{ flex: 'none' }}>
              Columns
            </Button>
          </Menu.Target>
          <Menu.Dropdown>
            {declared.map(({ header }) => (
              <Menu.Item
                key={header}
                aria-label={`${header}, ${shown.includes(header) ? 'shown' : 'hidden'}`}
                leftSection={
                  <Text size="sm" w="1em">
                    {shown.includes(header) ? '✓' : ''}
                  </Text>
                }
                onClick={() => {
                  setChosen(
                    shown.includes(header)
                      ? shown.filter((each) => each !== header)
                      : [...shown, header],
                  );
                }}
              >
                {header}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
      </Group>
      {measured}
    </Stack>
  );
}

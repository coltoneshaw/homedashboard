import { Box, Group, Stack } from '@mantine/core';
import { IconPlus } from '@tabler/icons-react';
import { Badge, Button, Icon, Text } from '@/shared/ds';
import { forWhen, got, stores, toBuy, toBuyAt, tonight } from './mealsSample';
import type { GroceryItem, Store } from './mealsSample';
import { Big, Tick } from './parts';
import { css } from './css';
import { body, isPhone, note } from './shape';
import type { FaceProperties, Shape } from './shape';

/**
What the family often buys and is not on the list now.
*/
const usual = ['Bananas', 'Bread', 'Yogurt', 'Coffee'] as const;

const forTonight = toBuy.filter((item) => item.forDate === tonight?.date);

/**
Room around a row: tight on a phone, more where the rows have two lines.
*/
function rowSpace(shape: Shape, isDetailed: boolean) {
  if (isPhone(shape)) return 'xs';
  return isDetailed ? 'md' : 'sm';
}

function Item({
  item,
  shape,
  isDetailed,
}: {
  item: GroceryItem;
  shape: Shape;
  isDetailed: boolean;
}) {
  const when = forWhen(item);
  const detail = [item.amount, when === undefined ? undefined : `for ${when}`]
    .filter(Boolean)
    .join(' · ');
  return (
    <Group gap="sm" wrap="nowrap" py={rowSpace(shape, isDetailed)} className={css('row')}>
      <Tick isDone={item.isGot} />
      <Stack gap={0} flex={1} miw={0}>
        <Text
          size={body(shape)}
          className={css('cut', ...(item.isGot ? ['struck'] : []))}
          {...(when === 'tonight' && !item.isGot ? { kind: 'strong' } : {})}
        >
          {item.name}
        </Text>
        {isDetailed && detail ? (
          <Text
            size={note(shape)}
            tone={when === 'tonight' ? 'attention' : 'quiet'}
            className={css('cut')}
          >
            {detail}
          </Text>
        ) : null}
      </Stack>
      {!isDetailed && when === 'tonight' ? (
        <Text size="sm" tone="attention" kind="strong">
          tonight
        </Text>
      ) : null}
    </Group>
  );
}

function StoreList({
  store,
  shape,
  isDetailed,
}: {
  store: Store;
  shape: Shape;
  isDetailed: boolean;
}) {
  const items = isDetailed
    ? [...toBuyAt(store), ...got.filter((item) => item.store === store)]
    : toBuyAt(store);
  return (
    <Stack gap={0}>
      <Group justify="space-between">
        <Text size="sm" kind="label">
          {store}
        </Text>
        <Text size="sm" tone="quiet">
          {toBuyAt(store).length}
        </Text>
      </Group>
      {items.map((item) => (
        <Item key={item.id} item={item} shape={shape} isDetailed={isDetailed} />
      ))}
    </Stack>
  );
}

/**
1x1: how many things are to buy, how many at each store, and what tonight
still needs.
*/
function Small({ shape }: { shape: Shape }) {
  return (
    <Stack gap="xs" className={css('fill')}>
      <Group gap="sm" align="baseline">
        <Big value={String(toBuy.length)} shape={shape} />
        <Text size="lg" kind="strong">
          to buy
        </Text>
      </Group>
      <Stack gap={0}>
        {stores.map((store) => (
          <Group key={store} gap="sm" wrap="nowrap" className={css('row')}>
            <Text size="md" flex={1} className={css('cut')}>
              {store}
            </Text>
            <Text size="md" kind="strong" className={css('count')}>
              {toBuyAt(store).length}
            </Text>
          </Group>
        ))}
      </Stack>
      <Stack gap={0} mt="auto">
        <Text size="sm" tone="attention" kind="strong">
          Tonight needs
        </Text>
        <Text size="md" kind="strong" className={css('cut')}>
          {forTonight.map((item) => item.name).join(', ')}
        </Text>
      </Stack>
    </Stack>
  );
}

/**
2x1: the list by store with a tick on each; what tonight needs is marked.
2x2 and the phone: adds how much of each and which dinner it is for, what
has been got, and adding to the list.
*/
function Lists({ shape }: { shape: Shape }) {
  const isDetailed = shape !== '2x1';
  return (
    <Stack gap="sm" className={css('fill')} justify="space-between">
      <Box className={css('columns')} __vars={{ '--columns': isPhone(shape) ? '1' : '2' }}>
        <StoreList store="Trader Joe's" shape={shape} isDetailed={isDetailed} />
        <Stack gap={isDetailed ? 'md' : 'xs'}>
          <StoreList store="Costco" shape={shape} isDetailed={isDetailed} />
          <StoreList store="Anywhere" shape={shape} isDetailed={isDetailed} />
        </Stack>
      </Box>
      {isDetailed ? (
        <Stack gap="sm" className={css('rule')} pt="sm">
          <Text size={note(shape)} tone="quiet">
            Add again
          </Text>
          <Group gap="xs">
            {usual.map((name) => (
              <Badge
                key={name}
                tone="plain"
                size="lg"
                leftSection={<Icon of={IconPlus} size="xs" />}
              >
                {name}
              </Badge>
            ))}
          </Group>
          <Group gap="sm">
            <Button
              kind="soft"
              size={isPhone(shape) ? 'xs' : 'sm'}
              leftSection={<Icon of={IconPlus} size="sm" />}
            >
              Add
            </Button>
          </Group>
        </Stack>
      ) : null}
    </Stack>
  );
}

export function GroceriesFace({ shape }: FaceProperties) {
  return shape === '1x1' ? <Small shape={shape} /> : <Lists shape={shape} />;
}

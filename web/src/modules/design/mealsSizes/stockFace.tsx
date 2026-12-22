import { Box, Group, Stack } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { Button, Icon, IconButton, Text } from '@/shared/ds';
import {
  isOld,
  mealsReady,
  oldest,
  places,
  readyMeals,
  stockIn,
  thawing,
  unplanned,
} from './mealsSample';
import type { StockItem } from './mealsSample';
import { Big } from './parts';
import { css } from './css';
import { body, isPhone, note } from './shape';
import type { FaceProperties, Shape } from './shape';

const openDay = unplanned[0];

/**
Room around a row: more on the 2x2, where the house's stock fills the tile.
*/
function rowSpace(shape: Shape, isDetailed: boolean) {
  if (shape === '2x2') return 'sm';
  return isDetailed ? 'xs' : 0;
}

function Row({
  item,
  shape,
  isDetailed,
  hasButtons = false,
}: {
  item: StockItem;
  shape: Shape;
  isDetailed: boolean;
  hasButtons?: boolean;
}) {
  const detail = item.keptFor ?? (item.since === undefined ? undefined : `in since ${item.since}`);
  return (
    <Group gap="sm" wrap="nowrap" py={rowSpace(shape, isDetailed)} className={css('row')}>
      <Stack gap={0} flex={1} miw={0}>
        <Text size={body(shape)} kind={isOld(item) ? 'strong' : 'body'} className={css('cut')}>
          {item.name}
        </Text>
        {isDetailed && detail ? (
          <Text
            size={note(shape)}
            tone={isOld(item) ? 'attention' : 'quiet'}
            className={css('cut')}
          >
            {isOld(item) ? `${detail}, ${String(item.weeks)} weeks` : detail}
          </Text>
        ) : null}
      </Stack>
      {!isDetailed && isOld(item) ? (
        <Text size="sm" tone="attention" kind="strong">
          {`${String(item.weeks)} wks`}
        </Text>
      ) : null}
      {hasButtons ? (
        <IconButton label={`One less ${item.name}`} icon={IconMinus} kind="soft" size="sm" />
      ) : null}
      <Text size={body(shape)} kind="strong" className={css('count')}>
        {String(item.count)}
      </Text>
      {hasButtons ? (
        <IconButton label={`One more ${item.name}`} icon={IconPlus} kind="soft" size="sm" />
      ) : null}
    </Group>
  );
}

/**
Sunday has nothing planned, and the dinner in longest could be it.
*/
function Suggestion({ shape, isInline = false }: { shape: Shape; isInline?: boolean }) {
  if (!openDay || !oldest) return null;
  const words = (
    <Stack gap={isInline ? 0 : 'xs'} miw={0}>
      <Text size={note(shape)} tone="attention" kind="strong">
        {`${openDay.weekday === 'Sun' ? 'Sunday' : openDay.weekday} has nothing planned`}
      </Text>
      <Text size={body(shape)} kind="strong" className={css('two')}>
        {`${oldest.name}, in longest`}
      </Text>
    </Stack>
  );
  const button = (
    <Group>
      <Button kind="family" size={isPhone(shape) ? 'xs' : 'sm'}>
        {`Have it ${openDay.weekday}`}
      </Button>
    </Group>
  );
  if (isInline) {
    return (
      <Group gap="md" wrap="nowrap">
        {words}
        {button}
      </Group>
    );
  }
  return (
    <Stack gap="xs">
      {words}
      {button}
    </Stack>
  );
}

/**
What is kept in the freezer for a planned dinner, and the day it comes out.
*/
function Thawing({ shape }: { shape: Shape }) {
  if (!thawing) return null;
  return (
    <Stack gap={0}>
      <Text size={note(shape)} tone="quiet" kind="strong">
        {`Kept ${thawing.keptFor ?? ''}`}
      </Text>
      <Text size={body(shape)} kind="strong" className={css('cut')}>
        {thawing.name}
      </Text>
      <Text size={note(shape)} className={css('cut')}>
        {`To the fridge ${thawing.thaw ?? ''}`}
      </Text>
    </Stack>
  );
}

function PutOneIn({ shape }: { shape: Shape }) {
  return (
    <Group>
      <Button
        kind="soft"
        size={isPhone(shape) ? 'xs' : 'sm'}
        leftSection={<Icon of={IconPlus} size="sm" />}
      >
        Put one in
      </Button>
    </Group>
  );
}

/**
1x1: how many dinners are ready to heat and which, with the one in too
long marked.
*/
function Small({ shape }: { shape: Shape }) {
  return (
    <Stack gap="xs" className={css('fill')}>
      <Group gap="sm" align="baseline" wrap="nowrap">
        <Big value={String(mealsReady)} shape={shape} />
        <Text size="lg" kind="strong">
          ready to heat
        </Text>
      </Group>
      <Stack gap={0} flex={1} justify="space-between">
        {readyMeals.map((item) => (
          <Row key={item.id} item={item} shape={shape} isDetailed={false} />
        ))}
      </Stack>
    </Stack>
  );
}

/**
2x1 and the phone: adds how long each has been in, and a dinner from the
freezer for a day with nothing planned.
*/
function Wide({ shape }: { shape: Shape }) {
  const list = (
    <Stack gap={0} flex={1} miw={0}>
      {readyMeals.map((item) => (
        <Row key={item.id} item={item} shape={shape} isDetailed />
      ))}
    </Stack>
  );
  if (isPhone(shape)) {
    return (
      <Stack gap="sm">
        {list}
        <Box className={css('rule')} pt="sm">
          <Suggestion shape={shape} />
        </Box>
      </Stack>
    );
  }
  return (
    <Group gap="lg" wrap="nowrap" align="stretch" className={css('fill')}>
      {list}
      <Stack w="34%" gap="sm" style={{ flexShrink: 0 }}>
        <Suggestion shape={shape} />
        <Box className={css('rule')} pt="sm">
          <Thawing shape={shape} />
        </Box>
        <Box mt="auto">
          <PutOneIn shape={shape} />
        </Box>
      </Stack>
    </Group>
  );
}

/**
2x2: everything in the house by where it is kept, with a count to change
on each, and the dinner for the empty day.
*/
function Large({ shape }: { shape: Shape }) {
  return (
    <Stack gap="md" className={css('fill')}>
      <Group gap="lg" wrap="nowrap" align="flex-start">
        <Stack gap={0} flex={1} miw={0}>
          <Text size="sm" kind="label">
            Freezer
          </Text>
          {stockIn('Freezer').map((item) => (
            <Row key={item.id} item={item} shape={shape} isDetailed hasButtons />
          ))}
        </Stack>
      </Group>
      <Group gap="lg" wrap="nowrap" align="flex-start">
        {places
          .filter((place) => place !== 'Freezer')
          .map((place) => (
            <Stack key={place} gap={0} flex={1} miw={0}>
              <Text size="sm" kind="label">
                {place}
              </Text>
              {stockIn(place).map((item) => (
                <Row key={item.id} item={item} shape={shape} isDetailed />
              ))}
            </Stack>
          ))}
      </Group>
      <Group
        gap="lg"
        wrap="nowrap"
        justify="space-between"
        className={css('rule')}
        pt="sm"
        mt="auto"
      >
        <Suggestion shape={shape} isInline />
        <PutOneIn shape={shape} />
      </Group>
    </Stack>
  );
}

export function StockFace({ shape }: FaceProperties) {
  if (shape === '1x1') return <Small shape={shape} />;
  if (shape === '2x2') return <Large shape={shape} />;
  return <Wide shape={shape} />;
}

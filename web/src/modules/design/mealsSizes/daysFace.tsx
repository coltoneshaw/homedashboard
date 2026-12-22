import { Box, Group, Stack } from '@mantine/core';
import { Button, Text } from '@/shared/ds';
import { ahead, toBuyFor, week } from './mealsSample';
import type { Dinner } from './mealsSample';
import { Face, Picture, Tick } from './parts';
import { css } from './css';
import { body, isPhone, note } from './shape';
import type { FaceProperties, Shape } from './shape';

function AheadLine({ dinner, shape }: { dinner: Dinner; shape: Shape }) {
  if (!dinner.ahead) return null;
  return (
    <Group gap="xs" wrap="nowrap">
      <Tick isDone={dinner.ahead.isDone} />
      <Text size={note(shape)} className={css('cut', ...(dinner.ahead.isDone ? ['struck'] : []))}>
        {dinner.ahead.note}
      </Text>
    </Group>
  );
}

function ToBuyLine({ dinner, shape }: { dinner: Dinner; shape: Shape }) {
  const count = toBuyFor(dinner.date);
  if (dinner.isPast) return null;
  if (count === 0) {
    return (
      <Text size={note(shape)} tone="quiet">
        Nothing to buy
      </Text>
    );
  }
  return (
    <Text size={note(shape)} tone="attention" kind="strong">
      {`${count} to buy`}
    </Text>
  );
}

function Card({ dinner, shape }: { dinner: Dinner; shape: Shape }) {
  if (!dinner.title) {
    return (
      <Box className={css('card')} mod={{ open: true }}>
        <Text size="sm" kind="strong">{`${dinner.weekday} ${dinner.day}`}</Text>
        <Text size={note(shape)} tone="attention" kind="strong">
          Nothing planned
        </Text>
        <Button kind="family" size="xs">
          Pick a dinner
        </Button>
      </Box>
    );
  }
  return (
    <Box className={css('card')} mod={{ past: dinner.isPast, today: dinner.isToday }}>
      <Group gap="xs" wrap="nowrap" justify="space-between">
        <Text size="sm" kind="strong">
          {dinner.isToday ? 'Tonight' : `${dinner.weekday} ${dinner.day}`}
        </Text>
        <Face cook={dinner.cook} keepsPlace />
      </Group>
      <Picture src={dinner.photo} title={dinner.title} className={css('cardPicture')} />
      <Text size={body(shape)} kind="strong" className={css('cut')}>
        {shape === '4x1' ? dinner.short : dinner.title}
      </Text>
      <Text size={note(shape)} tone="quiet" className={css('cut')}>
        {dinner.note}
      </Text>
      <AheadLine dinner={dinner} shape={shape} />
      <ToBuyLine dinner={dinner} shape={shape} />
    </Box>
  );
}

/**
The phone: the rest of the week as rows, each with its picture, how long
it takes, what to do ahead and how much is still to buy.
*/
function Rows({ shape }: { shape: Shape }) {
  return (
    <Stack gap={0}>
      {ahead.map((dinner) => (
        <Group
          key={dinner.date}
          gap="sm"
          wrap="nowrap"
          py="xs"
          align="flex-start"
          className={css('row')}
          mod={{ today: dinner.isToday }}
        >
          <Box className={css('weekday')} pt="xs">
            <Text size={body(shape)} kind="strong">
              {dinner.weekday}
            </Text>
          </Box>
          {dinner.title ? (
            <>
              <Picture src={dinner.photo} title={dinner.title} className={css('thumb')} />
              <Stack gap={0} flex={1} miw={0}>
                <Text size={body(shape)} kind="strong" className={css('cut')}>
                  {dinner.title}
                </Text>
                <Text size={note(shape)} tone="quiet" className={css('cut')}>
                  {dinner.note}
                </Text>
                <AheadLine dinner={dinner} shape={shape} />
                <ToBuyLine dinner={dinner} shape={shape} />
              </Stack>
              <Face cook={dinner.cook} />
            </>
          ) : (
            <Group flex={1} justify="space-between" pt="xs">
              <Text size={body(shape)} tone="attention" kind="strong">
                Nothing planned
              </Text>
              <Button kind="family" size="xs">
                Pick
              </Button>
            </Group>
          )}
        </Group>
      ))}
    </Stack>
  );
}

/**
2x2: the next four dinners as cards. 4x1: all seven days as cards.
*/
export function DaysFace({ shape }: FaceProperties) {
  if (isPhone(shape)) return <Rows shape={shape} />;
  const shown = shape === '2x2' ? ahead.slice(0, 4) : week;
  return (
    <Box className={css('cards')} data-shape={shape}>
      {shown.map((dinner) => (
        <Card key={dinner.date} dinner={dinner} shape={shape} />
      ))}
    </Box>
  );
}

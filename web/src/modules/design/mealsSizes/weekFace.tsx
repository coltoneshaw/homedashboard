import { Box, Group, Stack } from '@mantine/core';
import { Badge, Button, Text } from '@/shared/ds';
import { ahead, week } from './mealsSample';
import type { Dinner } from './mealsSample';
import { Face, Picture } from './parts';
import { css } from './css';
import { body, isPhone, note } from './shape';
import type { FaceProperties, Shape } from './shape';

function Weekday({ dinner, shape }: { dinner: Dinner; shape: Shape }) {
  return (
    <Box className={css('weekday')}>
      <Text size={body(shape)} kind="strong">
        {dinner.weekday}
      </Text>
    </Box>
  );
}

/**
1x1 and the phone: today and every day after it, a row each with the
dinner and who cooks; a day with nothing planned says so in coral. The
phone adds a small picture.
*/
function List({ shape }: { shape: Shape }) {
  const isWall = !isPhone(shape);
  return (
    <Stack gap={0} className={css('fill')} justify="space-between">
      {ahead.map((dinner) => (
        <Group
          key={dinner.date}
          gap="sm"
          wrap="nowrap"
          py={isWall ? 0 : 'xs'}
          className={css('row')}
          mod={{ today: dinner.isToday }}
        >
          <Weekday dinner={dinner} shape={shape} />
          {!isWall && dinner.title ? (
            <Picture src={dinner.photo} title={dinner.title} className={css('thumb')} />
          ) : null}
          {dinner.title ? (
            <>
              <Text size={body(shape)} className={css('cut')} flex={1}>
                {isWall ? dinner.short : dinner.title}
              </Text>
              <Face cook={dinner.cook} />
            </>
          ) : (
            <>
              <Text size={body(shape)} tone="attention" kind="strong" flex={1}>
                Nothing planned
              </Text>
              {isWall ? null : (
                <Button kind="family" size="xs">
                  Pick
                </Button>
              )}
            </>
          )}
        </Group>
      ))}
    </Stack>
  );
}

/**
2x1: the whole week, Monday to Sunday, a column a day with its picture,
the dinner and who cooks. Monday is faded, today is yellow, and a day with
nothing planned is dashed with a button to pick one.
*/
function Columns({ shape }: { shape: Shape }) {
  return (
    <Box className={css('days')}>
      {week.map((dinner) => (
        <Box
          key={dinner.date}
          className={css('dayColumn', ...(dinner.title ? [] : ['open']))}
          mod={{ past: dinner.isPast, today: dinner.isToday }}
        >
          <Group gap="xs" wrap="nowrap" justify="space-between">
            <Text size="sm" kind="strong">
              {dinner.weekday}
            </Text>
            <Text size="sm" tone="quiet">
              {dinner.day}
            </Text>
          </Group>
          {dinner.title ? (
            <>
              <Picture src={dinner.photo} title={dinner.title} className={css('dayPicture')} />
              <Text size="sm" kind="strong" className={css('two')}>
                {dinner.short}
              </Text>
              <Box className={css('cookSlot')}>
                <Face cook={dinner.cook} keepsPlace />
              </Box>
            </>
          ) : (
            <Stack gap="xs" flex={1} justify="center" align="center">
              <Text size={note(shape)} tone="attention" kind="strong" ta="center">
                Nothing yet
              </Text>
              <Badge tone="family">Pick</Badge>
            </Stack>
          )}
        </Box>
      ))}
    </Box>
  );
}

export function WeekFace({ shape }: FaceProperties) {
  return shape === '2x1' ? <Columns shape={shape} /> : <List shape={shape} />;
}

import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { useFitting } from '../layout/useFitting';
import { Tile } from '../layout/Tile';
import classes from '../layout/fit.module.css';
import press from '../internal/press.module.css';

interface MealDay {
  date: string;
  /**
  "Tue"
  */
  weekday: string;
  isToday?: boolean;
  dinner?: { title: string };
  /**
  The dinner can be changed or taken off from here, so its row is a button too.
  */
  canChange?: boolean;
}

interface MealWeekProperties {
  days: readonly MealDay[];
  /**
  Plans a dinner for a day that has none, or changes one marked canChange. With it, those rows are buttons.
  */
  onPlanDay?: (date: string) => void;
  /**
  Opens the Meals screen.
  */
  onOpen?: () => void;
  /**
  Opens meal planning. Leave out where planning is not offered.
  */
  onPlan?: () => void;
}

/**
The week's dinners as a list: one line a day with just the name, tonight
marked in yellow. Anything to do ahead of a dinner belongs in the calendar,
not here. A day with nothing planned is a dashed row, and tapping it plans one.
*/
export function MealWeek({ days, onPlanDay, onOpen, onPlan }: MealWeekProperties) {
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    days.map((day) => `${day.date}${day.dinner?.title ?? ''}`).join('|'),
  );
  const count = shown ?? days.length;
  return (
    <Tile label="Dinners this week" {...(onOpen ? { onOpen } : {})}>
      <Stack gap="xs" ref={ref} className={pick(classes, 'room')}>
        {days.slice(0, count).map((day) => {
          const { dinner } = day;
          // Said as a person would: "for tonight", "for Tue".
          const spoken = day.isToday ? 'tonight' : day.weekday;
          const row = (
            <Panel
              kind={dinner ? (day.isToday ? 'accent' : 'lane') : 'dashed'}
              radius="sm"
              px="sm"
              py="xs"
            >
              <Group gap="sm" wrap="nowrap" align="baseline">
                <Title order={5} miw="3ch">
                  {day.weekday}
                </Title>
                <Text kind="strong" flex={1} miw={0} {...(dinner ? {} : { c: 'dimmed' })}>
                  {dinner?.title ?? 'Not planned'}
                </Text>
              </Group>
            </Panel>
          );
          return onPlanDay && (!dinner || day.canChange) ? (
            <UnstyledButton
              key={day.date}
              aria-label={
                dinner ? `Change the dinner for ${spoken}` : `Plan a dinner for ${spoken}`
              }
              onClick={() => {
                onPlanDay(day.date);
              }}
            >
              {row}
            </UnstyledButton>
          ) : (
            <Box key={day.date}>{row}</Box>
          );
        })}
        {count < days.length ? (
          <MoreLine count={days.length - count} {...(onOpen ? { onOpen } : {})} />
        ) : null}
      </Stack>
      {onPlan ? (
        <Group mt="auto">
          <Button kind="quiet" size="sm" className={pick(press, 'tall')} onClick={onPlan}>
            Plan meals
          </Button>
        </Group>
      ) : null}
    </Tile>
  );
}

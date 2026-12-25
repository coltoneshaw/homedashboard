import { Box, Group, Stack, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { isDay, weekdayName } from '@/lib/dates';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { ReadWords } from '../base/Reading';
import { isReadable, useReading } from '../base/readingContext';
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
  const reading = useReading();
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
          const dayName = isDay(day.date) ? weekdayName(day.date) : day.weekday;
          const says = dinner ? `On ${dayName}, dinner is ${dinner.title}.` : undefined;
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
                  {dinner ? (
                    <ReadWords says={says} name={`${dayName}: ${dinner.title}`}>
                      {dinner.title}
                    </ReadWords>
                  ) : (
                    'Not planned'
                  )}
                </Text>
              </Group>
            </Panel>
          );
          // Read on: the words read, so the row is not also a button that plans.
          return onPlanDay && (!dinner || day.canChange) && !isReadable(reading, says) ? (
            <UnstyledButton
              key={day.date}
              onClick={() => {
                onPlanDay(day.date);
              }}
            >
              {row}
              {/* The name is what is on screen, then what a tap does. */}
              <VisuallyHidden>{dinner ? ' Change the dinner' : ' Plan a dinner'}</VisuallyHidden>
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

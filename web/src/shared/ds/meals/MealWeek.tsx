import { Box, Group, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { isDay, weekdayName } from '@/lib/dates';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { ReadWords } from '../base/Reading';
import { isReadable, useReading } from '../base/readingContext';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { FitList } from '../lists/FitList';
import { Tile } from '../layout/Tile';
import press from '../internal/press.module.css';
import classes from './MealWeek.module.css';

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
  return (
    <Tile label="Dinners this week" {...(onOpen ? { onOpen } : {})}>
      <FitList
        label="Dinners this week"
        noun="dinners"
        singular="dinner"
        items={days}
        keyOf={(day) => day.date}
        signature={days.map((day) => day.dinner?.title ?? '').join('|')}
        {...(onOpen ? { onMore: onOpen } : {})}
      >
        {(day) => {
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
              <Group gap="xs" wrap="wrap" align="baseline">
                <Title order={5} miw="3ch">
                  {day.weekday}
                </Title>
                <Text
                  kind="strong"
                  flex="1 1 9ch"
                  miw={0}
                  className={pick(classes, 'name')}
                  {...(dinner ? {} : { c: 'dimmed' })}
                >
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
          // Read on: the words read, so the row is not also a button that plans. It is drawn the
          // same, so nothing moves.
          if (onPlanDay && (!dinner || day.canChange) && isReadable(reading, says)) {
            // A button is as wide as its words; a div is as wide as the tile, so it is told to be a button's width.
            return (
              <UnstyledButton component="div" w="fit-content" maw="100%">
                {row}
              </UnstyledButton>
            );
          }
          return onPlanDay && (!dinner || day.canChange) ? (
            <UnstyledButton
              onClick={() => {
                onPlanDay(day.date);
              }}
            >
              {row}
              {/* The name is what is on screen, then what a tap does. */}
              <VisuallyHidden>{dinner ? ' Change the dinner' : ' Plan a dinner'}</VisuallyHidden>
            </UnstyledButton>
          ) : (
            <Box>{row}</Box>
          );
        }}
      </FitList>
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

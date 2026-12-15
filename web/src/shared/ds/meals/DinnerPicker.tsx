import { Group, SimpleGrid, Stack, UnstyledButton } from '@mantine/core';
import { Badge } from '../base/Badge';
import { Button } from '../base/Button';
import { Dialog } from '../base/Dialog';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { MealPicture } from './MealPicture';
import { StockAdder } from './StockAdder';

interface DinnerOption {
  id: string;
  title: string;
  photo?: string;
  /**
  "30 minutes", "Order in"
  */
  note?: string;
}

interface StockMeal {
  id: string;
  name: string;
  /**
  How many are in the house.
  */
  count: number;
}

interface DinnerPickerProperties {
  /**
  The day being planned, in words: "Sunday". Leave out to keep the picker closed.
  */
  day?: string;
  /**
  Meals already in the house, shown first: nothing to buy or cook.
  */
  stock?: readonly StockMeal[];
  /**
  The family's usual dinners.
  */
  options: readonly DinnerOption[];
  /**
  The chosen dinner. `stockId` is set when it comes out of what is in the house.
  */
  onPick: (choice: { title: string; stockId?: string }) => void;
  /**
  Adds a meal that is in the house. With it, the picker offers to add one.
  */
  onAddStock?: (name: string) => void;
  /**
  What is planned for the day now, when changing a day that already has a dinner.
  */
  current?: string;
  /**
  Takes the current dinner off the plan. One from the house goes back in stock.
  */
  onClear?: () => void;
  onClose: () => void;
}

/**
Picks a dinner for a day that has none. What is already in the house comes
first, with how many are left, then the family's usual dinners as pictures.
One tap chooses. For a day that already has a dinner it also offers to take
it off the plan.
*/
export function DinnerPicker({
  day,
  stock = [],
  options,
  onPick,
  onAddStock,
  current,
  onClear,
  onClose,
}: DinnerPickerProperties) {
  return (
    <Dialog
      opened={day !== undefined}
      onClose={onClose}
      title={day ? `Pick a dinner for ${day}` : ''}
      size="80%"
      centered
    >
      <Stack gap="md">
        {current && onClear ? (
          <Panel kind="lane" radius="sm" px="sm" py="xs">
            <Group gap="sm" justify="space-between">
              <Text>
                Planned now: <b>{current}</b>
              </Text>
              <Button kind="quiet" size="sm" onClick={onClear}>
                Take it off the plan
              </Button>
            </Group>
          </Panel>
        ) : null}
        <Stack gap="xs">
          <Text kind="label">In the house</Text>
          {stock.length === 0 ? <Text tone="quiet">Nothing in stock yet.</Text> : null}
          <SimpleGrid cols={{ base: 1, sm: 2, lg: 4 }} spacing="xs">
            {stock.map((meal) => (
              <UnstyledButton
                key={meal.id}
                onClick={() => {
                  onPick({ title: meal.name, stockId: meal.id });
                }}
              >
                <Panel kind="accent" radius="sm" px="sm" py="xs">
                  <Group gap="sm" wrap="nowrap" justify="space-between">
                    <Text kind="strong" truncate>
                      {meal.name}
                    </Text>
                    <Badge tone="plain">{`${meal.count} left`}</Badge>
                  </Group>
                </Panel>
              </UnstyledButton>
            ))}
          </SimpleGrid>
          {onAddStock ? <StockAdder onAdd={onAddStock} /> : null}
        </Stack>

        <Stack gap="xs">
          <Text kind="label">Usual dinners</Text>
          <SimpleGrid cols={{ base: 2, sm: 3, lg: 6 }} spacing="md">
            {options.map((option) => (
              <UnstyledButton
                key={option.id}
                onClick={() => {
                  onPick({ title: option.title });
                }}
              >
                <Panel p="sm" h="100%">
                  <Stack gap="xs">
                    <MealPicture
                      title={option.title}
                      {...(option.photo ? { src: option.photo } : {})}
                    />
                    <Stack gap={0}>
                      <Text kind="strong">{option.title}</Text>
                      {option.note ? (
                        <Text size="sm" tone="quiet">
                          {option.note}
                        </Text>
                      ) : null}
                    </Stack>
                  </Stack>
                </Panel>
              </UnstyledButton>
            ))}
          </SimpleGrid>
        </Stack>
      </Stack>
    </Dialog>
  );
}

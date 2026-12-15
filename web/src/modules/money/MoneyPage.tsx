import {
  Badge,
  Box,
  Button,
  Flex,
  Grid,
  Group,
  Stack,
  Text,
  ThemeIcon,
  Title,
} from '@mantine/core';
import { IconLock } from '@tabler/icons-react';
import { useState } from 'react';
import {
  GoalDrawing,
  goalStanding,
  MarkRow,
  Notice,
  PaceBar,
  PageBar,
  PersonAvatar,
  PinPad,
  samplePeople,
  SchemeToggle,
  Tile,
} from '@/shared/ds';
import { Screen } from '@/shared/board';
import { useGoals } from '@/modules/goals/goalsStore';
import { byAttention, isOverLimit, paceWords, usedWords } from './budgetWords';
import {
  sampleApprovals,
  sampleCategories,
  sampleCheckIn,
  sampleDecided,
  sampleEatingOutYear,
  sampleMonth,
} from './moneyFixtures';
import type { Approval, Decision } from './moneyFixtures';

const answerWords = { yes: 'Yes', 'not-now': 'Not now' } as const;

/**
Who asked for something, as a face and the words beside it.
*/
function Asked({ approval }: { approval: Approval }) {
  const asker = samplePeople.find((person) => person.id === approval.askerId);
  return (
    <Group gap="md" wrap="nowrap" flex={1} miw={0}>
      {asker ? <PersonAvatar name={asker.name} color={asker.color} /> : null}
      <Stack gap={0} miw={0}>
        <Text fw={700}>{approval.what}</Text>
        <Text size="sm" c="dimmed">
          {asker ? `${asker.name} · ${approval.detail}` : approval.detail}
        </Text>
      </Stack>
    </Group>
  );
}

/**
The Money screen, drafted on sample data. It opens locked behind the parent
PIN. Unlocked it shows the month's budget as bars against how much of the
month has gone, the money goals, what is waiting for a yes, and the year so
far. No amount of money is ever shown, locked or not: percentages, bars,
counts and words only. Answers last only on this screen until the budget is
connected.
*/
export function MoneyPage() {
  const { goals } = useGoals();
  const [isUnlocked, setIsUnlocked] = useState(false);
  const [waiting, setWaiting] = useState<readonly Approval[]>(sampleApprovals);
  const [decided, setDecided] = useState<readonly Decision[]>(sampleDecided);
  const [isCheckedIn, setIsCheckedIn] = useState(false);

  const decide = (approval: Approval, answer: Decision['answer']) => {
    setWaiting((previous) => previous.filter((each) => each.id !== approval.id));
    setDecided((previous) => [{ ...approval, answer }, ...previous]);
  };

  const categories = byAttention(sampleCategories);
  const over = categories.filter((category) => isOverLimit(category)).length;
  const moneyGoals = goals.filter(
    (goal) => goal.pillar === 'Financial' && goal.progress.kind !== 'group',
  );
  const monthsUnder = sampleEatingOutYear.filter((mark) => mark.state === 'done').length;

  return (
    <Screen
      active="/money"
      people={samplePeople}
      header={
        <PageBar
          title={`Money · ${sampleMonth.name}`}
          actions={
            <>
              {isUnlocked ? (
                <Button
                  leftSection={<IconLock aria-hidden />}
                  onClick={() => {
                    setIsUnlocked(false);
                  }}
                >
                  Lock
                </Button>
              ) : null}
              <SchemeToggle />
            </>
          }
        />
      }
    >
      {isUnlocked ? (
        <Grid columns={24} gap="md" align="stretch" flex={1}>
          <Grid.Col span={{ base: 24, lg: 9 }}>
            <Stack gap="md" h="100%">
              <Box flex={1}>
                <Tile
                  label="This month's budget"
                  hint={`Day ${sampleMonth.day} of ${sampleMonth.days} · the line is today`}
                >
                  <Text c={over > 0 ? 'coral' : 'dimmed'} fw={700}>
                    {over > 0
                      ? `${over} of ${categories.length} at their limit`
                      : 'Every category has room left'}
                  </Text>
                  <Stack
                    gap="xs"
                    flex={1}
                    justify="space-between"
                    role="list"
                    aria-label="Budget by category"
                  >
                    {categories.map((category) => (
                      <Box key={category.id} role="listitem">
                        <Group justify="space-between" wrap="nowrap" gap="sm">
                          <Text fw={700}>{category.name}</Text>
                          <Group gap="sm" wrap="nowrap">
                            <Text size="sm" c="dimmed" visibleFrom="xs">
                              {paceWords(category, sampleMonth.gone)}
                            </Text>
                            <Badge
                              variant={isOverLimit(category) ? 'filled' : 'default'}
                              {...(isOverLimit(category) ? { color: 'coral' } : {})}
                            >
                              {usedWords(category)}
                            </Badge>
                          </Group>
                        </Group>
                        <PaceBar
                          value={Math.min(category.used, 100)}
                          pace={sampleMonth.gone}
                          label={`${category.name}, ${usedWords(category)}`}
                          size="lg"
                          {...(isOverLimit(category) ? { color: 'coral' } : {})}
                        />
                      </Box>
                    ))}
                  </Stack>
                </Tile>
              </Box>
              <Tile label="How the year is going" hint="Eating out" h="auto">
                <Group gap="lg" justify="space-between" align="center">
                  <Stack gap={0}>
                    <Title order={3}>{`${monthsUnder} of 12 months under`}</Title>
                    <Text c="dimmed">Coral is a month that went over.</Text>
                  </Stack>
                  <Box flex={1} miw="60%">
                    <MarkRow
                      marks={sampleEatingOutYear}
                      label="Months under the eating out limit"
                    />
                  </Box>
                </Group>
              </Tile>
            </Stack>
          </Grid.Col>

          <Grid.Col span={{ base: 24, lg: 8 }}>
            <Stack gap="md" h="100%">
              <Tile label="Waiting for a yes" hint="Parents decide" h="auto">
                {waiting.length === 0 ? (
                  <Notice kind="empty" title="Nothing is waiting" />
                ) : (
                  <Stack gap="md" role="list" aria-label="Waiting for a yes">
                    {waiting.map((approval) => (
                      <Flex
                        key={approval.id}
                        gap="sm"
                        role="listitem"
                        direction={{ base: 'column', sm: 'row' }}
                        align={{ base: 'stretch', sm: 'center' }}
                      >
                        <Asked approval={approval} />
                        <Group gap="sm" wrap="nowrap">
                          <Button
                            color="sun"
                            onClick={() => {
                              decide(approval, 'yes');
                            }}
                          >
                            Yes
                          </Button>
                          <Button
                            variant="default"
                            onClick={() => {
                              decide(approval, 'not-now');
                            }}
                          >
                            Not now
                          </Button>
                        </Group>
                      </Flex>
                    ))}
                  </Stack>
                )}
              </Tile>
              <Box flex={1}>
                <Tile tone="quiet" label="Decided">
                  <Stack gap="md" role="list" aria-label="Decided">
                    {decided.map((decision) => (
                      <Group key={decision.id} gap="sm" wrap="nowrap" role="listitem">
                        <Asked approval={decision} />
                        <Badge variant={decision.answer === 'yes' ? 'filled' : 'default'}>
                          {answerWords[decision.answer]}
                        </Badge>
                      </Group>
                    ))}
                  </Stack>
                </Tile>
              </Box>
              <Tile tone="sun" label="Monthly check-in" h="auto">
                <Group justify="space-between" gap="md">
                  <Stack gap={0}>
                    <Title order={4}>
                      {isCheckedIn ? 'Done for this month' : sampleCheckIn.when}
                    </Title>
                    <Text>{isCheckedIn ? 'Next one in a month.' : sampleCheckIn.detail}</Text>
                  </Stack>
                  <Button
                    variant="default"
                    onClick={() => {
                      setIsCheckedIn((previous) => !previous);
                    }}
                  >
                    {isCheckedIn ? 'Undo' : 'We did it'}
                  </Button>
                </Group>
              </Tile>
            </Stack>
          </Grid.Col>

          <Grid.Col span={{ base: 24, lg: 7 }}>
            <Stack gap="md" h="100%">
              <Box flex={1}>
                <Tile label="Money goals" hint="How far, never how much">
                  {moneyGoals.length === 0 ? (
                    <Notice kind="empty" title="No money goals yet" />
                  ) : (
                    <Stack gap="sm" flex={1} justify="space-between">
                      {moneyGoals.map((goal) => (
                        <Stack key={goal.id} gap={0}>
                          <Group justify="space-between" wrap="nowrap">
                            <Text fw={700}>{goal.title}</Text>
                            <Text size="sm" c="dimmed">
                              {goalStanding(goal.progress)}
                            </Text>
                          </Group>
                          <GoalDrawing progress={goal.progress} label={goal.title} size="lg" />
                        </Stack>
                      ))}
                    </Stack>
                  )}
                </Tile>
              </Box>
              <Notice
                kind="not-connected"
                title="Sample content"
                detail="These bars are made up until the budget is connected."
              />
            </Stack>
          </Grid.Col>
        </Grid>
      ) : (
        <Stack flex={1} align="center" justify="center">
          <Tile h="auto" isRaised>
            <Stack gap="lg" align="center" ta="center" p="lg">
              <ThemeIcon size="xl" variant="default">
                <IconLock aria-hidden />
              </ThemeIcon>
              <Stack gap="xs">
                <Title order={2}>Money is for parents</Title>
                <Text c="dimmed">Tap the parent PIN to open it.</Text>
              </Stack>
              <PinPad
                onComplete={() => {
                  setIsUnlocked(true);
                }}
              />
              <Text size="sm" c="dimmed">
                Sample screen: any four numbers open it
              </Text>
            </Stack>
          </Tile>
        </Stack>
      )}
    </Screen>
  );
}

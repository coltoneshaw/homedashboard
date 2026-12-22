import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { PersonJobsTile, RewardsTile, StarBankTile, WheelSheet } from './BoardTiles';
import { sampleChores } from './choresFixtures';
import { GrabsSheet, GrabsTile } from './GrabsTiles';
import { MyJobsTile, MyStarsTile } from './MineTiles';
import { WeekTile } from './WeekTile';

const GRABS = 'chores.grabs';

export const grabsWidget = defineWidget({
  id: GRABS,
  isSample: true,
  name: 'Up for grabs',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  Component: GrabsTile,
});

export const grabsSheet = defineSheet({ id: GRABS, Component: GrabsSheet });

export const myJobsWidget = defineWidget({
  id: 'chores.mine',
  name: 'My jobs',
  sizes: ['2x2', '2x3', '1x2', '1x3', '2x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyJobsTile,
});

export const myStarsWidget = defineWidget({
  id: 'chores.stars',
  name: 'My stars',
  sizes: ['2x1', '1x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyStarsTile,
});

export const weekWidget = defineWidget({
  id: 'chores.week',
  name: 'Jobs this week',
  sizes: ['2x2', '2x3', '2x1'],
  parse: noSettings,
  Component: WeekTile,
});

const PERSON_JOBS = 'chores.person';

const jobChoices = sampleChores.map((person) => ({
  id: `${PERSON_JOBS}:${person.id}`,
  label: `${person.name}'s jobs`,
  settings: { personId: person.id },
}));

function parsePerson(raw: unknown): { personId: number } {
  return {
    personId:
      typeof raw === 'object' &&
      raw !== null &&
      'personId' in raw &&
      typeof raw.personId === 'number'
        ? raw.personId
        : -1,
  };
}

export const personJobsWidget = defineWidget({
  id: PERSON_JOBS,
  name: "A person's jobs",
  sizes: ['1x3', '1x2', '2x2', '2x3'],
  parse: parsePerson,
  useChoices: () => jobChoices,
  Component: PersonJobsTile,
});

export const starBankWidget = defineWidget({
  id: 'chores.bank',
  name: 'Family stars',
  sizes: ['1x1', '2x1', '3x1'],
  parse: noSettings,
  Component: StarBankTile,
});

export const rewardsWidget = defineWidget({
  id: 'chores.rewards',
  name: 'What stars can buy',
  sizes: ['2x2', '2x1', '1x2', '3x1'],
  parse: noSettings,
  Component: RewardsTile,
});

export const wheelSheet = defineSheet({ id: 'chores.wheel', Component: WheelSheet });

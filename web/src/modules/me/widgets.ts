import { defineWidget } from '@/shared/board';
import { sampleCards } from './cardFixtures';
import { PersonTile } from './PersonTile';

const PERSON_TILE = 'me.person';

const choices = sampleCards.map((card) => ({
  id: `${PERSON_TILE}:${card.id}`,
  label: card.name,
  settings: { personId: card.id },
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

export const personWidget = defineWidget({
  id: PERSON_TILE,
  name: "A person's day",
  sizes: ['1x1', '1x2', '2x1'],
  parse: parsePerson,
  useChoices: () => choices,
  Component: PersonTile,
});

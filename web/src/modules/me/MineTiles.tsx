import { useFamily, useFrame } from '@/shared/board';
import { MyDay, WhatsNext } from './MyDay';

/**
One person's events today, on their own board. A kid gets bigger rows. Nothing on a board that is nobody's.
*/
export function MyDayTile() {
  const personId = useFrame()?.personId;
  const person = useFamily().people.find((candidate) => candidate.id === personId);
  return person ? <MyDay personId={person.id} isBig={person.isKid} /> : null;
}

/**
The very next thing in a person's day, in the biggest type on the screen.
*/
export function WhatsNextTile() {
  const personId = useFrame()?.personId;
  const person = useFamily().people.find((candidate) => candidate.id === personId);
  return person ? <WhatsNext personId={person.id} /> : null;
}

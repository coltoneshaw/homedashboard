import type { PersonDetail, Session } from '@/lib/wire';

/**
True when only this person may change their own PIN, role and sign-in name,
and whoever is signed in is not them: a parent who already has a PIN. It is
what keeps one parent from signing in as the other. The server enforces it;
this is so the page can say so before anyone types.
*/
export function isTheirsAlone(person: PersonDetail, session: Session): boolean {
  return person.role === 'parent' && person.hasPin && session.personId !== person.id;
}

/**
The sentence the server answers with, for the page to say first.
*/
export function onlyTheyCan(person: PersonDetail): string {
  return `Only ${person.name} can change this.`;
}

/**
The house personas the browser tests run against: Alex and Jo are parents,
Fi is a kid. They are the only names a spec, a screenshot or a seed here may
use. `seed.ts` renames the binary's sample family to these.
*/
export const family = [
  { name: 'Alex', initial: 'A', color: '#9ec9ff', role: 'parent' },
  { name: 'Jo', initial: 'J', color: '#ffb3d4', role: 'parent' },
  { name: 'Fi', initial: 'F', color: '#9be7b8', role: 'kid' },
] as const;

/**
The seed's PINs: Alex's (a parent), Jo's (the second parent) and Fi's (a kid).
*/
export const pins = { parent: '1234', secondParent: '4321', kid: '2580' } as const;

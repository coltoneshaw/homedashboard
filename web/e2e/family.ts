/**
The house personas the browser tests run against: Alex and Jo are parents,
Fi and Wren are kids. They are the only names a spec, a screenshot or a seed here
may use, and the binary's own seed already uses them.
*/
export const family = [
  { name: 'Alex', initial: 'A', color: '#9ec9ff', role: 'parent' },
  { name: 'Jo', initial: 'J', color: '#ffb3d4', role: 'parent' },
  { name: 'Fi', initial: 'F', color: '#9be7b8', role: 'kid' },
  { name: 'Wren', initial: 'W', color: '#cbb8ff', role: 'kid' },
] as const;

/**
The seed's PINs: Alex's (a parent), and Jo's (the second parent). Fi has none.
*/
export const pins = { parent: '1234', secondParent: '4321' } as const;

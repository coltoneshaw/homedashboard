/**
The fixture family the browser tests run against: two parents and two kids,
in household order. They are the only names a spec, a screenshot or a seed
here may use. `seed.ts` renames the binary's sample family to these.
*/
export const family = [
  { name: 'Alex', initial: 'A', color: '#9ec9ff', role: 'parent' },
  { name: 'Jo', initial: 'J', color: '#ffb3d4', role: 'parent' },
  { name: 'Finn', initial: 'F', color: '#9be7b8', role: 'kid' },
  { name: 'Wren', initial: 'W', color: '#cbb8ff', role: 'kid' },
] as const;

/**
The seed's PINs: the first parent's, and the second parent's. The kids have none.
*/
export const pins = { parent: '1234', secondParent: '4321' } as const;

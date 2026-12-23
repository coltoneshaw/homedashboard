/**
Jobs nobody owns: whoever does one gets its stars.
*/
export const sampleGrabs = [
  { id: 'g-bins', title: 'Take out the bins', stars: 2, due: 'Due yesterday', isOverdue: true },
  { id: 'g-dish', title: 'Empty the dishwasher', stars: 1, due: 'Due today' },
  { id: 'g-mail', title: 'Bring in the mail', stars: 1, due: 'By Thursday' },
] as const;

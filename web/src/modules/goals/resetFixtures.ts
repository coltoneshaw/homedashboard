/**
Sample content for the draft Sunday reset: what there is to set up for the week to come.
*/
export const sampleNextWeek = {
  streak: 'Best streak: Winston made the bed 5 days in a row',
  items: [
    {
      id: 'meals',
      title: 'Meals',
      detail: '5 of 7 nights planned',
      action: 'Plan the rest',
      done: 'Planned',
    },
    {
      id: 'away',
      title: 'Colton is away',
      detail: 'Wednesday to Friday',
      action: 'Turn travel mode on',
      done: 'Travel mode on',
    },
    {
      id: 'teams',
      title: 'Chore teams swap',
      detail: 'Colton + Winston · Haley + Philip',
      action: 'Swap them',
      done: 'Swapped',
    },
    {
      id: 'adventure',
      title: 'First adventure',
      detail: 'Pick one for January',
      action: 'Pick it',
      done: 'Picked',
    },
  ],
} as const;

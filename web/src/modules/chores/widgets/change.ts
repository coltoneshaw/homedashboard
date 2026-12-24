/**
This week's stars against last week's, in words, from the change the server counts: "+2 on last week", "-3 on last week", "Same as last week".
*/
export function changeWords(change: number): string {
  if (change === 0) return 'Same as last week';
  return `${change > 0 ? '+' : '-'}${Math.abs(change)} on last week`;
}

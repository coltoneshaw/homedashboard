const whole = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  maximumFractionDigits: 0,
});
const withCents = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' });

/**
US dollars as words: 1246 is "$1,246". With `cents` the cents show: 1246.5 is "$1,246.50".
*/
export function formatDollars(value: number, options: { cents?: boolean } = {}): string {
  return (options.cents === true ? withCents : whole).format(value);
}

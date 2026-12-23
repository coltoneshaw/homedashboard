// The guard that keeps the wall on one design system: a color or a size is
// written in src/shared/ds/theme (tokens.ts) and nowhere else. A component that
// needs one passes a theme key ("md", "sun") or reads a CSS variable.
//
// Runs as part of `yarn lint`. Admin pages are stock Mantine and are skipped.
import { globSync, readFileSync } from 'node:fs';

const hexColor = /#(?:[0-9a-f]{3}|[0-9a-f]{6}|[0-9a-f]{8})\b/i;
const colorFunction = /\b(?:rgba?|hsla?|oklch)\(/;
const rawLength = /\d(?:px|rem)\b/;
const numericSizeProp =
  /\s(?:fz|p|px|py|pt|pb|pl|pr|m|mx|my|mt|mb|ml|mr|gap|spacing|radius|size|w|h|miw|mih|maw|mah)=\{[1-9]/;

const cssRules = [
  ['raw color', hexColor],
  ['raw color', colorFunction],
  ['raw length', rawLength],
];
const componentRules = [...cssRules, ['numeric size prop', numericSizeProp]];

function isGuardedSource(path) {
  return !(
    path.startsWith('src/shared/ds/theme/') ||
    path.startsWith('src/test/') ||
    path.startsWith('src/lib/') ||
    path.startsWith('src/modules/system/') ||
    path.includes('Admin') ||
    path.includes('.test.') ||
    path.endsWith('Fixtures.ts')
  );
}

// A bar or track is capped in real px (--wall-bar-max); a spacing token is rem and grows on the wall.
const barFiles = ['CategoryBars', 'PaceBar', 'Segments'];
const barHeightFromSpacing = /\bheight:\s*var\(--mantine-spacing/;

const offenses = [];
function check(path, rules) {
  for (const [index, line] of readFileSync(path, 'utf8').split('\n').entries()) {
    for (const [name, rule] of rules) {
      if (rule.test(line)) offenses.push(`${path}:${index + 1}  ${name}: ${line.trim()}`);
    }
  }
}

const styles = globSync('src/**/*.module.css');
const sources = globSync('src/**/*.{ts,tsx}').filter((path) => isGuardedSource(path));
if (styles.length === 0 || sources.length === 0) {
  console.error('design system: found nothing to check; run from web/');
  process.exit(1);
}
for (const path of styles) {
  check(path, cssRules);
  if (barFiles.some((name) => path.endsWith(`${name}.module.css`)))
    check(path, [['bar height from a rem spacing token', barHeightFromSpacing]]);
}
for (const path of sources) check(path, componentRules);

if (offenses.length > 0) {
  console.error('design system: raw values outside src/shared/ds/theme\n');
  for (const offense of offenses) console.error(`  ${offense}`);
  console.error(
    '\nUse a theme key or a CSS variable. New values go in src/shared/ds/theme/tokens.ts.',
  );
  process.exit(1);
}
console.log(`design system: ${styles.length} CSS modules and ${sources.length} sources clean`);

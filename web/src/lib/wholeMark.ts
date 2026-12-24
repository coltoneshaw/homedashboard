/**
The attribute the app's entry script sets on `<html>` as its very last
statement. A script that has loaded without it did not run to its end: cut
short where it still parses, or it threw. `public/loadAgain.js` names it too
(a plain script cannot import), and a test holds the two equal.
*/
export const WHOLE_ATTRIBUTE = 'data-whole';

/**
The statement the build adds as the last bytes of the entry script
(`vite.config.ts`). The self-update reads a new script's end for it
(`lib/wholeApp.ts`).
*/
export const WHOLE_MARK = `\n;document.documentElement.setAttribute("${WHOLE_ATTRIBUTE}","");\n`;

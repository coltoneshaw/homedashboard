import { createTheme } from '@mantine/core';

/**
The Mantine theme for the few Mantine parts the wall uses (the modal shell):
the wall's own fonts, so nothing on the wall falls back to the Admin look.
Everything else on the wall is CSS modules and tokens.css.
*/
export const wallMantineTheme = createTheme({
  primaryColor: 'dark',
  fontFamily: "'Nunito Variable', Nunito, system-ui, sans-serif",
  headings: { fontFamily: "'Fredoka Variable', Fredoka, sans-serif" },
  defaultRadius: 'xl',
});

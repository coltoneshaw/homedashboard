import { createTheme, DEFAULT_THEME } from '@mantine/core';

/**
Admin is plain, stock Mantine on purpose [ADM-5].
*/
export const adminTheme = createTheme({
  primaryColor: 'indigo',
  // Words are a dark grey, never pure black: black is kept for nothing at all,
  // so a page of names does not read as heavier than what can be pressed on it.
  black: DEFAULT_THEME.colors.gray[8],
  defaultRadius: 'md',
  components: {
    // Badges carry status words that Mantine otherwise clips with an ellipsis
    // inside table cells. Let every badge size to its text.
    Badge: {
      styles: { root: { maxWidth: 'none' }, label: { overflow: 'visible' } },
    },
  },
});

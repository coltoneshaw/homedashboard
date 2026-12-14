import { createTheme } from '@mantine/core';

/**
Admin is plain Mantine with its default font: no wall styles.
*/
export const adminTheme = createTheme({
  primaryColor: 'indigo',
  fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',
  defaultRadius: 'md',
  components: {
    // Badges carry status words that Mantine otherwise clips with an ellipsis
    // inside table cells. Let every badge size to its text.
    Badge: {
      styles: { root: { maxWidth: 'none' }, label: { overflow: 'visible' } },
    },
  },
});

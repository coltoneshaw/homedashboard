import { createTheme } from '@mantine/core';

/**
Admin is plain, stock Mantine on purpose [ADM-5].
*/
export const adminTheme = createTheme({
  primaryColor: 'indigo',
  defaultRadius: 'md',
  components: {
    // Badges carry status words that Mantine otherwise clips with an ellipsis
    // inside table cells. Let every badge size to its text.
    Badge: {
      styles: { root: { maxWidth: 'none' }, label: { overflow: 'visible' } },
    },
  },
});

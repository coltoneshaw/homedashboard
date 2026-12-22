import '@mantine/core/styles.css';
import '@mantine/dates/styles.css';
import '@mantine/schedule/styles.css';
import '@fontsource-variable/fredoka';
import '@fontsource-variable/nunito';
import { createRoot } from 'react-dom/client';
import { everyday, ThemedMantine } from '@/shared/ds';
import { MealsSizesPage } from './MealsSizesPage';

const root = document.querySelector('#root');
if (!root) throw new Error('root element missing');
createRoot(root).render(
  <ThemedMantine surface={everyday}>
    <MealsSizesPage />
  </ThemedMantine>,
);

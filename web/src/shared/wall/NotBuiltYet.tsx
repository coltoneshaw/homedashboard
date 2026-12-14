import { Alert } from '@mantine/core';
import { AdminPage } from '@/shared/ui/AdminPage';
import { EmptyState } from './EmptyState';
import classes from './NotBuiltYet.module.css';
import { TopBar } from './TopBar';
import { cx } from './cx';

interface NotBuiltYetProperties {
  /**
  The screen's name, as its heading.
  */
  name: string;
  /**
  `admin` draws it as a plain Admin page.
  */
  variant?: 'wall' | 'admin';
}

/**
The page every route starts as: the screen's name and a plain statement that
it is not built yet. Each one is replaced by its owner; when none is left this
goes too.
*/
export function NotBuiltYet({ name, variant = 'wall' }: NotBuiltYetProperties) {
  if (variant === 'admin') {
    return (
      <AdminPage title={name}>
        <Alert color="gray" title="Not built yet">
          This page arrives with its package.
        </Alert>
      </AdminPage>
    );
  }
  return (
    <>
      <TopBar title={name} />
      <main className={cx(classes, 'main')}>
        <EmptyState title="Not built yet" body={`${name} arrives with its package.`} />
      </main>
    </>
  );
}

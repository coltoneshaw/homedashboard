import { Stack } from '@mantine/core';
import type { CSSProperties, ReactNode } from 'react';
import { adminAsideWide } from '@/shared/ds';
import classes from './AdminColumns.module.css';

const asideWide = { '--admin-aside': adminAsideWide } as CSSProperties;

interface AdminColumnsProperties {
  /**
  Lists and history: the wide column, and first when the columns stack.
  */
  children?: ReactNode;
  /**
  Settings and small forms: the narrow column beside the lists.
  */
  aside?: ReactNode;
}

/**
The one layout of an Admin section: lists and history in the wide column,
settings and small forms in a narrow one (420 px) beside them, and one
column with the lists first below 1200 px. A section with only settings is
the narrow column alone.
*/
export function AdminColumns({ children, aside }: AdminColumnsProperties) {
  if (children === undefined || children === null) {
    return (
      <Stack gap="xl" className={classes['narrow']} style={asideWide} data-column="narrow">
        {aside}
      </Stack>
    );
  }
  return (
    <div className={classes['columns']} style={asideWide}>
      <Stack gap="xl" miw={0} data-column="wide">
        {children}
      </Stack>
      {aside === undefined || aside === null ? null : (
        <Stack gap="xl" miw={0} data-column="narrow">
          {aside}
        </Stack>
      )}
    </div>
  );
}

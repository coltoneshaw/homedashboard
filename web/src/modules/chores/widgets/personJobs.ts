import { defineSheet } from '@/shared/board';
import { PERSON_JOBS } from './ids';
import { PersonJobsSheet } from './PersonJobsSheet';

export const personJobsSheet = defineSheet({ id: PERSON_JOBS, Component: PersonJobsSheet });

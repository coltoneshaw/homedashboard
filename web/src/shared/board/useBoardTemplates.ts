import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { ProjectInput, ProjectTemplate } from '@/lib/wire';

const projects = keysFor('projects');

/**
The templates a parent may start a board from: those that come with the app,
then the ones parents saved. A screen that cannot read them offers an empty
board only.
*/
export function useBoardTemplates() {
  return useQuery({
    queryKey: projects.sub('templates'),
    queryFn: async ({ signal }): Promise<readonly ProjectTemplate[]> => {
      const { templates } = await api('GET /projects/templates', { signal });
      return templates;
    },
    retry: false,
  });
}

/**
Starts a project from a template: its board, its list of tasks shared out
among who helps, on its day. Answers with the project, so the screen can open
its board.
*/
export function useStartProject() {
  return useChange('POST /projects', (given: ProjectInput) => ({
    body: given,
  }));
}

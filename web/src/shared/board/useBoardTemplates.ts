import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { Project, ProjectChange, ProjectNew, ProjectTemplate } from '@/lib/wire';

const projects = keysFor('projects');

/**
The templates a parent may start a board from: those that come with the app,
then the ones parents saved. A screen that cannot read them offers an empty
board only.
*/
export function useBoardTemplates() {
  return useQuery({
    queryKey: projects.sub('templates'),
    queryFn: async (): Promise<readonly ProjectTemplate[]> => {
      const { templates } = await api('GET /projects/templates');
      return templates;
    },
    retry: false,
  });
}

/**
A saved template's lists and the tiles it keeps, read once a parent picks it to
start a board from. Nothing is read for a template that comes with the app,
which keeps no tiles.
*/
export function useTemplateDetail(template: ProjectTemplate | undefined) {
  const id = template?.isSaved === true ? template.id : undefined;
  return useQuery({
    queryKey: projects.sub('templates', { id: id ?? 0 }),
    queryFn: () => api('GET /projects/templates/{id}', { path: { id: id ?? 0 } }),
    enabled: id !== undefined,
    retry: false,
  });
}

/**
Starts a project from a template: its board, its list of tasks shared out
among who helps, on its day. Answers with the project, so the screen can open
its board.
*/
export function useStartProject() {
  return useChange('POST /projects', (given: ProjectNew) => ({
    body: given,
  }));
}

/**
Every project the reader may see, going first: a board finds its own by its
key, and Admin lists the ones put away.
*/
export function useProjects() {
  return useQuery({
    queryKey: projects.sub('list'),
    queryFn: async (): Promise<readonly Project[]> => {
      const { projects: list } = await api('GET /projects');
      return list;
    },
    retry: false,
  });
}

/**
Puts a project away (its board and list leave the dock, its day the
calendar) or brings it back. Nothing is deleted.
*/
export function useProjectState() {
  return useChange('PUT /projects/{id}/state', (given: { id: number; isGoing: boolean }) => ({
    path: { id: given.id },
    body: { state: given.isGoing ? 'going' : 'over' },
  }));
}

/**
Saves a project as a template of this parent's own: its rows, notes and tiles.
*/
export function useSaveTemplate() {
  return useChange('POST /projects/{id}/template', (given: { id: number; name: string }) => ({
    path: { id: given.id },
    body: { name: given.name },
  }));
}

/**
Renames a saved template.
*/
export function useRenameTemplate() {
  return useChange('PATCH /projects/templates/{id}', (given: { id: number; name: string }) => ({
    path: { id: given.id },
    body: { name: given.name },
  }));
}

/**
Removes a saved template. Projects made from it keep going.
*/
export function useRemoveTemplate() {
  return useChange('DELETE /projects/templates/{id}', (id: number) => ({ path: { id } }));
}

/**
Changes a project: its name, or its day and hours. Moving the day from one
date to another moves the open rows with a day along with it.
*/
export function useChangeProject() {
  return useChange('PATCH /projects/{id}', (given: { id: number; change: ProjectChange }) => ({
    path: { id: given.id },
    body: given.change,
  }));
}

/**
Adds a list to a project. The server refuses a seventh list, a name the
project already has and a project that is over.
*/
export function useAddProjectList() {
  return useChange(
    'POST /projects/{id}/lists',
    (given: { id: number; name: string; usesPrice: boolean }) => ({
      path: { id: given.id },
      body: { name: given.name, ...(given.usesPrice && { usesPrice: true }) },
    }),
  );
}

/**
Renames one of a project's lists.
*/
export function useRenameProjectList() {
  return useChange(
    'PATCH /projects/{id}/lists/{listId}',
    (given: { id: number; listId: number; name: string }) => ({
      path: { id: given.id, listId: given.listId },
      body: { name: given.name },
    }),
  );
}

/**
Puts one of a project's lists away, with its rows. The tasks list stays.
*/
export function usePutAwayProjectList() {
  return useChange(
    'DELETE /projects/{id}/lists/{listId}',
    (given: { id: number; listId: number }) => ({
      path: { id: given.id, listId: given.listId },
    }),
  );
}

/**
Brings a put-away list of a project back, at the end of its lists.
*/
export function useBringBackProjectList() {
  return useChange(
    'POST /projects/{id}/lists/{listId}/back',
    (given: { id: number; listId: number }) => ({
      path: { id: given.id, listId: given.listId },
    }),
  );
}

/**
Links a goal to a project. The server refuses a goal the parent may not see,
a seventh goal and a project that is over.
*/
export function useLinkProjectGoal() {
  return useChange('POST /projects/{id}/goals', (given: { id: number; seriesId: number }) => ({
    path: { id: given.id },
    body: { seriesId: given.seriesId },
  }));
}

/**
Drops a goal from a project. The goal itself is not touched.
*/
export function useUnlinkProjectGoal() {
  return useChange(
    'DELETE /projects/{id}/goals/{seriesId}',
    (given: { id: number; seriesId: number }) => ({
      path: { id: given.id, seriesId: given.seriesId },
    }),
  );
}

/**
Links a project to one budget category, in place of any it linked before. The
server takes a parent only. ref is the budget app's own id for the category.
*/
export function useLinkProjectMoney() {
  return useChange('PUT /projects/{id}/money', (given: { id: number; ref: string }) => ({
    path: { id: given.id },
    body: { ref: given.ref },
  }));
}

/**
Drops a project's budget category. The category itself is not touched.
*/
export function useUnlinkProjectMoney() {
  return useChange('DELETE /projects/{id}/money/{ref}', (given: { id: number; ref: string }) => ({
    path: { id: given.id, ref: given.ref },
  }));
}

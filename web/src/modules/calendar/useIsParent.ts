import { useSession } from '@/shared/board';

/**
Whether a parent is signed in at this screen, as the server says. Only then
are the controls that add, change and remove events drawn; the server
refuses anyone else whatever is drawn.
*/
export function useIsParent(): boolean {
  const { data } = useSession();
  return data?.authenticated === true && data.canAdmin;
}

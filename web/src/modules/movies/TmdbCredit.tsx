import { Text } from '@/shared/ds';

/**
TMDB's required notice, in words, wherever its posters are shown.
*/
export function TmdbCredit() {
  return (
    <Text size="xs" tone="quiet">
      This application uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise
      approved by TMDB.
    </Text>
  );
}

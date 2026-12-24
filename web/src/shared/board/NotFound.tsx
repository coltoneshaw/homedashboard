import { Link } from 'react-router';
import { Button, Notice } from '@/shared/ds';
import { Page } from './Page';

/**
Page not found: an address nothing answers, one this reader may not open, or
a page whose board the server does not send them (GET /boards/{key} answers
404). A page of the wall like any other, in its theme and with its dock, and
one way back. It takes no place from its address: a closed page and one
that does not exist read the same.
*/
export function NotFound() {
  return (
    <Page title="Page not found" isNowhere>
      <Notice
        kind="empty"
        title="Nothing here"
        action={
          <Button kind="primary" component={Link} to="/today">
            Go to Today
          </Button>
        }
      />
    </Page>
  );
}

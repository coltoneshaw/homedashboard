import { Navigate } from 'react-router';

/**
`/admin` itself has no page: it goes to People.
*/
export function AdminHome() {
  return <Navigate to="/admin/people" replace />;
}

import { useState } from "react";
import { ApiError } from "../../api/ticketing.js";

export default function StaffAccess({ session, children }) {
  const [accessStatus, setAccessStatus] = useState(null);

  // S18-01/07: unmount the protected subtree on access loss to discard its results and effects.
  function handleAccessError(error) {
    if (!(error instanceof ApiError) || ![401, 403].includes(error.status)) return false;
    setAccessStatus(error.status);
    return true;
  }

  if (!session || accessStatus === 401) {
    return <p className="staff-access" role="alert">Sign in with a staff account to continue.</p>;
  }
  if (session.role !== "STAFF" || accessStatus === 403) {
    return <p className="staff-access" role="alert">Access denied. A staff account is required.</p>;
  }

  return <section className="staff-access">{children(handleAccessError)}</section>;
}

/**
 * More grants than a short screen holds. Both surfaces that show the token
 * scope fields have to keep every one of them, and the buttons under them,
 * reachable when the lists do not fit.
 */
export const OVERFLOWING_GRANTS = {
  projectGrants: [
    'agents:read', 'agents:create', 'agents:update', 'agents:delete',
    'sessions:create', 'sessions:read', 'sessions:delete',
    'runs:create', 'runs:read', 'runs:cancel',
    'environments:read', 'environments:create', 'environments:update', 'environments:delete',
    'files:read', 'files:write', 'files:delete',
  ],
  organisationGrants: [
    'projects:read', 'projects:create', 'projects:update', 'projects:delete',
    'members:read', 'members:manage',
    'model_providers:read', 'model_providers:manage',
    'secrets:read', 'secrets:manage',
  ],
}

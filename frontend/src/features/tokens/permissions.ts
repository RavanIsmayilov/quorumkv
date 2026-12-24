export const PERMISSIONS = [
  { value: 'read', label: 'Read keys' },
  { value: 'write', label: 'Write keys' },
  { value: 'watch', label: 'Watch changes' },
  { value: 'namespace_admin', label: 'Manage namespaces' },
  { value: 'cluster_inspect', label: 'See the cluster' },
  { value: 'cluster_admin', label: 'Manage nodes and tokens' },
  { value: 'snapshot_admin', label: 'Manage snapshots' },
]

const LABELS = new Map(PERMISSIONS.map(({ value, label }) => [value, label]))

export function describePermissions(permissions: string[]) {
  if (permissions.length === PERMISSIONS.length) return 'Everything'
  return permissions.map((permission) => LABELS.get(permission) ?? permission).join(', ')
}

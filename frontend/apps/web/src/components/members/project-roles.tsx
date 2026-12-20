import { PROJECT_ABILITIES, PROJECT_ROLE_LABELS } from '@/calc/member-roles'
import { ProjectRole } from '@/api/contract'
import { SectionHeader } from '@/components/branded'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'

const ROLES = Object.values(ProjectRole)

/** The project roles against what each lets somebody do. */
export function ProjectRoles() {
  return (
    <section>
      <SectionHeader title="What each role can do" />
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>
              <span className="sr-only">Ability</span>
            </TableHead>
            {ROLES.map((role) => (
              <TableHead key={role}>{PROJECT_ROLE_LABELS[role]}</TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {PROJECT_ABILITIES.map(({ ability, roles }) => (
            <TableRow key={ability}>
              <TableCell>{ability}</TableCell>
              {ROLES.map((role) => (
                <TableCell key={role} className={roles.includes(role) ? 'font-medium text-success' : 'text-fg-muted'}>
                  {roles.includes(role) ? 'Yes' : 'No'}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </section>
  )
}

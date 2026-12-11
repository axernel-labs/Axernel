// The generated enums are the single source of every state, phase, event
// type, role and error code. A hand-written twin of any of them shadows the
// generated one under `export *` and silently stops fixtures from
// typechecking against the API's own shapes.
//
// Resource modules (`api/<resource>.ts`) re-export the schema types a screen
// uses under the API's own names, so a page imports `type Agent` from
// `@/api/agents`, and enum constants from here.
export * from './generated/types'

export const ResourceOwner = {
  Platform: "platform",
  Organisation: "organisation",
  Project: "project",
} as const;

export type ResourceOwner = (typeof ResourceOwner)[keyof typeof ResourceOwner];

export type OrganisationResourceOwner = typeof ResourceOwner.Platform | typeof ResourceOwner.Organisation;
export type ProjectResourceOwner = typeof ResourceOwner.Platform | typeof ResourceOwner.Project;

export function organisationResourceOwner(value: string): OrganisationResourceOwner {
  if (value === ResourceOwner.Platform || value === ResourceOwner.Organisation) {
    return value;
  }
  throw new TypeError("Expected a platform or organisation owner.");
}

export function projectResourceOwner(value: string): ProjectResourceOwner {
  if (value === ResourceOwner.Platform || value === ResourceOwner.Project) {
    return value;
  }
  throw new TypeError("Expected a platform or project owner.");
}

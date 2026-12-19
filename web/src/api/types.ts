export type GrantDTO = { permission: string; unitId: string; patientId: string };
export type SessionDTO = { actorId: string; facilityId: string; grants: GrantDTO[]; csrfToken: string };

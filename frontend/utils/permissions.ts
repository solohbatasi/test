export const hasPermission = (permissions: readonly string[] | undefined, required: string) =>
  Boolean(permissions?.includes(required))

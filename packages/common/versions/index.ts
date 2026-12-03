const collator = new Intl.Collator('en', { numeric: true })

export const compare = (a: string, b: string) => collator.compare(a, b)

export const outdated = (version: string, minimum: string) => compare(version, minimum) < 0

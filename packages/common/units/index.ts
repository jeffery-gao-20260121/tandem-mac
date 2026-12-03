export type Nested<T> = T & { children?: Nested<T>[] }

export const within = (path: string, ancestor: string) => path === ancestor || path.startsWith(`${ancestor}/`)

export const leaf = (path: string) => path.slice(path.lastIndexOf('/') + 1)

export const lineage = (path: string) => path.split('/').map((_segment, index, segments) => segments.slice(0, index + 1).join('/'))

export function nest<T extends { path: string; parent: string | null }>(items: T[], order: (a: T, b: T) => number = () => 0): Nested<T>[] {
  const known = new Set(items.map((item) => item.path))
  const level = (parent: string | null): Nested<T>[] =>
    items
      .filter((item) => (item.parent !== null && known.has(item.parent) ? item.parent : null) === parent)
      .sort(order)
      .map((item) => {
        const children = level(item.path)
        return children.length ? { ...item, children } : { ...item }
      })
  return level(null)
}

export const flatten = <T>(nodes: Nested<T>[], depth = 0): Array<{ node: Nested<T>; depth: number }> =>
  nodes.flatMap((node) => [{ node, depth }, ...flatten(node.children ?? [], depth + 1)])

export function prune<T>(nodes: Nested<T>[], match: (node: T) => boolean): Nested<T>[] {
  return nodes.flatMap((node) => {
    const children = prune(node.children ?? [], match)
    if (!match(node) && !children.length) return []
    return [children.length ? { ...node, children } : { ...node, children: undefined }]
  })
}

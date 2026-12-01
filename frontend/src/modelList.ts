// The opening Models menu lists embedded demos and every file in
// models/library/gonetlogotest. A featured entry is a path. After it
// loads, the session's model name is the file name, and the menu should
// still show that entry as selected.

export function modelSelectValue(names: string[], current: string): string {
  if (!current) return ''
  if (names.includes(current)) return current
  const cur = current.replace(/\\/g, '/')
  const hit = names.find((name) => {
    const slash = name.replace(/\\/g, '/')
    return slash.endsWith('/' + cur)
  })
  return hit ?? ''
}

export function modelOptions(names: string[], current: string): string[] {
  if (!current || modelSelectValue(names, current)) return names
  return [current, ...names]
}

export function modelLabel(name: string): string {
  const slash = name.replace(/\\/g, '/')
  const base = slash.slice(slash.lastIndexOf('/') + 1)
  return base.replace(/\.nlogo(?:x3d|x|3d)?$/i, '')
}

// Labels for the Open Model dialog. Paths stay relative to the models
// directory. library/ is the NetLogo Models Library and gnl/ is the
// GoNetLogo collection.

export function libraryTitle(path: string): string {
  const slash = folderPath(path)
  if (slash === '') return 'Models'
  if (slash === 'library') return 'Models Library'
  if (slash === 'gnl') return 'GoNetLogo Models'
  if (slash === 'mine') return 'My Models'
  if (slash.startsWith('library/')) return slash.slice('library/'.length)
  if (slash.startsWith('gnl/')) return slash.slice('gnl/'.length)
  return slash
}

export function libraryEntryLabel(entry: { name: string; path: string; directory: boolean }): string {
  if (entry.directory) {
    if (entry.path === 'library') return 'Models Library'
    if (entry.path === 'gnl') return 'GoNetLogo Models'
    if (entry.path === 'mine') return 'My Models'
    return `${entry.name}/`
  }
  return entry.name.replace(/\.nlogox3d$|\.nlogo3d$|\.nlogox$|\.nlogo$/i, '')
}

// showLibraryPath is true for a nested folder, where the title is the
// remainder and the path line shows the full location.
export function showLibraryPath(path: string): boolean {
  const slash = folderPath(path)
  return slash !== '' && slash !== 'library' && slash !== 'gnl' && slash !== 'mine'
}

function folderPath(path: string): string {
  return path.replace(/\\/g, '/').replace(/^\/+|\/+$/g, '')
}

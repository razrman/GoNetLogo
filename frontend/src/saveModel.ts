// saveNotice is the banner after a model is written into models/gnl.
export function saveNotice(name: string, skipped: readonly string[]): string {
  const saved = `Saved ${name} in GoNetLogo Models`
  if (skipped.length === 0) return saved
  return `${saved}. Left beside the original model: ${skipped.join(', ')}`
}

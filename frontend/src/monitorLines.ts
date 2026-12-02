// NetLogo base hues at the exact color number the bars use (15, 25, ...).
// The step matches pkg/nl/color.go so a swatch is the same color as the note.
const SWATCH: Record<string, string> = {
  red: 'rgb(215, 50, 41)',
  orange: 'rgb(241, 106, 21)',
  yellow: 'rgb(237, 237, 49)',
  lime: 'rgb(44, 209, 59)',
  cyan: 'rgb(84, 196, 196)',
  blue: 'rgb(52, 93, 169)',
  violet: 'rgb(124, 80, 164)',
  magenta: 'rgb(167, 27, 106)',
  pink: 'rgb(224, 127, 150)',
  green: 'rgb(89, 176, 60)',
  turquoise: 'rgb(29, 159, 120)',
  sky: 'rgb(45, 141, 190)',
}

// monitorLines keeps newlines as separate rows. A blank row is kept so a
// trailing break does not disappear.
export function monitorLines(reading: string): string[] {
  return reading.split('\n')
}

// monitorSwatch is the CSS color for a line that starts with a NetLogo
// color name and two spaces, such as "red  T0  ACOUSTIC GRAND PIANO".
export function monitorSwatch(line: string): string | undefined {
  const name = line.split(/\s{2,}/, 1)[0]
  if (!name || name !== name.toLowerCase()) return undefined
  return SWATCH[name]
}

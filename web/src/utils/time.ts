// Times as people say them: "just now", "5 min ago", "14:32", "Tue 14:32", "3 Dec".

export function clockTime(d: Date): string {
  return d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
}

/** A short, friendly time for a list of recent events. */
export function whenText(iso: string, now: Date = new Date()): string {
  const d = new Date(iso)
  const secs = (now.getTime() - d.getTime()) / 1000
  if (secs < 45) return 'just now'
  if (secs < 3600) return `${Math.round(secs / 60)} min ago`
  const sameDay = d.toDateString() === now.toDateString()
  if (sameDay) return clockTime(d)
  if (secs < 6 * 86400) return `${d.toLocaleDateString(undefined, { weekday: 'short' })} ${clockTime(d)}`
  return d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' })
}

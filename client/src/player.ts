const KEY = 'spacegoats.playerId'
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/

// playerId returns this device's player id, creating and saving one on first use.
// If localStorage is unavailable (e.g. some private modes) the id lasts for this page load only.
export function playerId(): string {
  try {
    const saved = localStorage.getItem(KEY)
    if (saved && UUID.test(saved)) return saved
  } catch {}
  const id = uuidV4()
  try {
    localStorage.setItem(KEY, id)
  } catch {}
  return id
}

// crypto.randomUUID only exists on HTTPS and localhost, so build a v4 UUID from
// getRandomValues, which also works on plain-HTTP LAN addresses (e.g. a phone
// testing the dev server).
function uuidV4(): string {
  const b = crypto.getRandomValues(new Uint8Array(16))
  b[6] = (b[6] & 0x0f) | 0x40
  b[8] = (b[8] & 0x3f) | 0x80
  const h = Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('')
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`
}

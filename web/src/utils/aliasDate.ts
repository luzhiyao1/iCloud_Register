import dayjs from 'dayjs'
import timezone from 'dayjs/plugin/timezone'
import utc from 'dayjs/plugin/utc'

dayjs.extend(utc)
dayjs.extend(timezone)

const SHANGHAI_TIME_ZONE = 'Asia/Shanghai'
const ALIAS_DATE_FORMAT = 'YYYY-MM-DD HH:mm'

// iCloud may return ISO strings or Unix timestamps. Normalize both to milliseconds
// before sorting and formatting so the browser's local timezone never affects the result.
export function parseAliasCreatedAt(value?: string): number | null {
  const raw = value?.trim()
  if (!raw) return null

  if (/^\d+$/.test(raw)) {
    const timestamp = Number(raw)
    if (!Number.isFinite(timestamp)) return null
    return timestamp < 1_000_000_000_000 ? timestamp * 1000 : timestamp
  }

  const parsed = dayjs.utc(raw)
  return parsed.isValid() ? parsed.valueOf() : null
}

export function formatAliasCreatedAt(value?: string): string {
  const timestamp = parseAliasCreatedAt(value)
  return timestamp === null ? '-' : dayjs(timestamp).tz(SHANGHAI_TIME_ZONE).format(ALIAS_DATE_FORMAT)
}

export function compareAliasCreatedAt(a?: string, b?: string): number {
  const left = parseAliasCreatedAt(a)
  const right = parseAliasCreatedAt(b)

  if (left === null && right === null) return 0
  if (left === null) return 1
  if (right === null) return -1
  return left - right
}

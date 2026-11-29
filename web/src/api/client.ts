import { apiErrorText } from "@/i18n"
import { serverText } from "@/i18n/server"
import type { Role, User } from "@/lib/permissions"

export class ApiError extends Error {
  readonly status: number
  /** The text the server sent, before it was put into the language of the panel. */
  readonly serverMessage: string
  /** Seconds to wait, from a Retry-After header. */
  readonly retryAfter: number | null
  /** The lines of an import file that have a problem, when the server names them. */
  readonly rows: ImportProblem[]

  constructor(
    status: number,
    message: string,
    retryAfter: number | null = null,
    rows: ImportProblem[] = [],
  ) {
    super(serverText(apiErrorText(message)))
    this.name = "ApiError"
    this.serverMessage = message
    this.status = status
    this.retryAfter = retryAfter
    this.rows = rows
  }
}

let csrfToken = ""
let onUnauthorized: (() => void) | null = null

/** The session's CSRF token, sent with every request that can change state. */
export function setCsrfToken(token: string): void {
  csrfToken = token
}

/** Called when a request that needed a session gets 401, so the interface can sign out. */
export function setUnauthorizedHandler(handler: (() => void) | null): void {
  onUnauthorized = handler
}

const safeMethods = new Set(["GET", "HEAD", "OPTIONS"])

interface Options {
  body?: unknown
  /** A CSV file to send as it is, instead of a JSON body. */
  csv?: string
  /** Requests that are allowed to answer 401 without ending the session, such as the sign-in itself. */
  expectUnauthorized?: boolean
}

export async function api<T = void>(
  method: string,
  path: string,
  { body, csv, expectUnauthorized = false }: Options = {},
): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" }
  if (body !== undefined) headers["Content-Type"] = "application/json"
  if (csv !== undefined) headers["Content-Type"] = "text/csv; charset=utf-8"
  if (!safeMethods.has(method.toUpperCase()) && csrfToken) headers["X-CSRF-Token"] = csrfToken

  let response: Response
  try {
    response = await fetch(path, {
      method,
      headers,
      credentials: "same-origin",
      body: csv !== undefined ? csv : body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, "Cannot reach the server")
  }

  if (response.status === 401 && !expectUnauthorized) onUnauthorized?.()
  if (!response.ok) {
    const detail = await errorDetail(response)
    throw new ApiError(response.status, detail.message, retryAfter(response), detail.rows)
  }
  // A 204, or a 202 that carries no body, has nothing to parse.
  if (response.status === 204) return undefined as T
  const text = await response.text()
  if (text === "") return undefined as T
  return JSON.parse(text) as T
}

export interface ImportProblem {
  line: number
  error: string
}

async function errorDetail(
  response: Response,
): Promise<{ message: string; rows: ImportProblem[] }> {
  try {
    const data: unknown = await response.json()
    if (typeof data === "object" && data !== null && "error" in data) {
      const rows =
        "rows" in data && Array.isArray(data.rows)
          ? (data.rows as ImportProblem[]).filter(
              (r) => typeof r?.line === "number" && typeof r?.error === "string",
            )
          : []
      if (typeof data.error === "string") return { message: data.error, rows }
    }
  } catch {
    // The body is not JSON: fall through to the generic text.
  }
  return { message: `Request failed (${response.status})`, rows: [] }
}

function retryAfter(response: Response): number | null {
  const value = Number(response.headers.get("Retry-After"))
  return Number.isFinite(value) && value > 0 ? value : null
}

export type DeviceKind =
  | "router"
  | "switch"
  | "ap"
  | "firewall"
  | "server"
  | "nas"
  | "printer"
  | "camera"
  | "iot"
  | "host"
  | "unknown"

export interface Device {
  id: number
  mac: string
  ip: string
  /** The one IPv6 address of the device, in canonical form, empty when it has none. */
  ip6: string
  /** 0 to 100: how sure the classifier is about the kind. */
  kindScore: number
  /** At most 5 short phrases: why the kind was chosen, or the candidates when it is unknown. */
  kindReasons: string[]
  hostname: string
  vendor: string
  kind: DeviceKind
  description: string
  /** The system nmap guessed, such as "Linux 5.3 - 5.4". Empty when nmap never ran. */
  osGuess: string
  source: string
  online: boolean
  manual: boolean
  label: string
  notes: string
  kindLocked: boolean
  /** A person marked the device as known. A scan creates devices untrusted. */
  trusted: boolean
  /** The group a person chose, or null. */
  groupId: number | null
  /** The effective group: the chosen one, else the first group whose ranges hold the address. */
  group: GroupRef | null
  /** True when `group` comes from the ranges and nobody chose it. */
  groupAuto: boolean
  /** What a person knows about the device. A scan never writes these. */
  owner: string
  location: string
  serial: string
  /** The end of the warranty as YYYY-MM-DD, or empty. */
  warrantyUntil: string
  /** Lower case, sorted. */
  tags: string[]
  /** Fields of the person's own, in the order they were made. */
  fields: DeviceField[]
  version: number
  firstSeenAt: string
  lastSeenAt: string
  x: number | null
  y: number | null
}

export interface DeviceField {
  name: string
  value: string
}

export interface DeviceQuery {
  q?: string
  online?: boolean
  trusted?: boolean
  /** A group id, or "none" for the devices without a group. */
  group?: number | "none"
  /** Only the devices with this tag. */
  tag?: string
}

export function listDevices(query: DeviceQuery = {}): Promise<Device[]> {
  const params = new URLSearchParams()
  if (query.q) params.set("q", query.q)
  if (query.online !== undefined) params.set("online", String(query.online))
  if (query.trusted !== undefined) params.set("trusted", String(query.trusted))
  if (query.group !== undefined) params.set("group", String(query.group))
  if (query.tag) params.set("tag", query.tag)
  const suffix = params.size > 0 ? `?${params.toString()}` : ""
  return api<{ devices: Device[] }>("GET", `/api/devices${suffix}`).then((body) => body.devices)
}

export type ScanStatus = "running" | "done" | "failed" | "cancelled"

export interface Scan {
  id: number
  target: string
  status: ScanStatus
  startedAt: string
  finishedAt: string | null
  error: string
  deviceCount: number
  linkCount: number
  containerCount: number
}

export async function listScans(): Promise<Scan[]> {
  const body = await api<{ scans: Scan[] }>("GET", "/api/scans")
  return body.scans
}

/** Starts a scan. With nmap true the scan runs nmap for devices nothing else could type. */
/** Stops the running scan: it ends as cancelled and nothing it found is applied. */
export async function cancelScan(id: number): Promise<void> {
  await api("POST", `/api/scans/${id}/cancel`)
}

export function startScan(nmap = false): Promise<Scan> {
  return api<Scan>("POST", "/api/scans", nmap ? { body: { nmap: true } } : {})
}

export interface NmapState {
  /** The program was found. */
  available: boolean
  /** discovery.nmap is on, so every scan runs nmap. */
  enabled: boolean
  reason: string
}

/** Asks nmap about one device in the background. The new data shows when the topology changes. */
export function identifyDevice(id: number): Promise<void> {
  return api<void>("POST", `/api/devices/${id}/identify`)
}

/** Sends a Wake on LAN packet to a device. The answer does not say whether the machine woke. */
export function wakeDevice(id: number): Promise<void> {
  return api<void>("POST", `/api/devices/${id}/wake`)
}

export function getNmap(): Promise<NmapState> {
  return api<NmapState>("GET", "/api/nmap")
}

export interface Link {
  id: number
  aDeviceId: number
  aPort: string
  bDeviceId: number
  bPort: string
  source: string
  lastSeenAt: string
}

export interface PortMapping {
  hostIp: string
  hostPort: number
  containerPort: number
  proto: string
}

export interface ContainerNetwork {
  name: string
  ip: string
}

export interface Container {
  id: string
  deviceId: number
  name: string
  image: string
  state: string
  composeProject: string
  ports: PortMapping[]
  networks: ContainerNetwork[]
  firstSeenAt: string
  lastSeenAt: string
}

/** Whether the Docker daemon can be read right now, and if not, why. */
export interface DockerState {
  enabled: boolean
  available: boolean
  reason: string
}

export interface ContainerList {
  containers: Container[]
  docker: DockerState
}

/**
 * Fetches an export as a file. The server answers an error with a message, which a plain
 * download link would save as the file, so the request is made here and the file is saved
 * only when it is one.
 */
export async function downloadExport(format: string): Promise<{ blob: Blob; filename: string }> {
  let response: Response
  try {
    response = await fetch(`/api/export/${format}`, { credentials: "same-origin" })
  } catch {
    throw new ApiError(0, "Cannot reach the server")
  }
  if (response.status === 401) onUnauthorized?.()
  if (!response.ok) throw new ApiError(response.status, (await errorDetail(response)).message)
  const name = /filename="?([^";]+)"?/.exec(response.headers.get("Content-Disposition") ?? "")?.[1]
  return { blob: await response.blob(), filename: name ?? `netscribe.${format}` }
}

export type ChangeKind =
  | "device_added"
  | "device_online"
  | "device_offline"
  | "device_changed"
  | "link_added"
  | "link_removed"
  | "container_added"
  | "container_removed"
  | "tls_changed"
  | "tls_expiring"

export interface Change {
  id: number
  scanId: number
  kind: ChangeKind
  entityId: string
  summary: string
  at: string
}

/** The newest changes first. */
/** The single sign-on buttons the sign in page shows. An empty object means none. */
export interface Providers {
  oidc?: { name: string }
}

export function getProviders(): Promise<Providers> {
  return api<Providers>("GET", "/api/auth/providers", { expectUnauthorized: true })
}

export async function listChanges(limit = 200): Promise<Change[]> {
  const body = await api<{ changes: Change[] }>("GET", `/api/changes?limit=${limit}`)
  return body.changes
}

export function listContainers(): Promise<ContainerList> {
  return api<ContainerList>("GET", "/api/containers")
}

export interface Topology {
  devices: Device[]
  links: Link[]
  containers: Container[]
}

export function getTopology(): Promise<Topology> {
  return api<Topology>("GET", "/api/topology")
}

export function moveDevice(id: number, x: number, y: number): Promise<void> {
  return api("PUT", `/api/devices/${id}/position`, { body: { x, y } })
}

/** A network interface read from a device over SNMP. */
export interface DeviceInterface {
  id: number
  deviceId: number
  name: string
  mac: string
  ip: string
  up: boolean
}

/** An open port of a device. */
export interface TlsCert {
  subject: string
  sans: string[]
  issuer: string
  notBefore: string
  notAfter: string
  /** SHA-256 of the certificate, lower case hex. */
  fingerprint: string
}

export interface Service {
  id: number
  deviceId: number
  /** The address the service answered on: empty for the IPv4 address, else the IPv6 one. */
  ip: string
  /** The certificate the service presented in a handshake, null when none was read. */
  tls: TlsCert | null
  port: number
  proto: string
  name: string
  /** What the service said about itself, such as the HTTP Server header. May be empty. */
  banner: string
  firstSeenAt: string
  lastSeenAt: string
  /** Why the open port deserves a look, or null when it is not on the list. */
  risk: Risk | null
}

export interface Risk {
  severity: "medium" | "high"
  message: string
  /** Stable id of the rule, for example "telnet". */
  code: string
  /** One sentence: what an attacker gains. */
  why: string
}

export interface DeviceDetail {
  device: Device
  interfaces: DeviceInterface[]
  services: Service[]
}

export async function listServices(deviceId?: number): Promise<Service[]> {
  const suffix = deviceId === undefined ? "" : `?deviceId=${deviceId}`
  const body = await api<{ services: Service[] }>("GET", `/api/services${suffix}`)
  return body.services
}

export async function getDeviceDetail(id: number): Promise<DeviceDetail> {
  const body = await api<{
    device: Device
    interfaces?: DeviceInterface[]
    services?: Service[]
  }>("GET", `/api/devices/${id}`)
  return { device: body.device, interfaces: body.interfaces ?? [], services: body.services ?? [] }
}

export async function getDevice(id: number): Promise<Device> {
  return (await getDeviceDetail(id)).device
}

/** What a person writes about a device. Every part is optional in a request. */
export interface DeviceDetails {
  owner: string
  location: string
  serial: string
  /** YYYY-MM-DD, or empty. */
  warrantyUntil: string
  tags: string[]
  fields: DeviceField[]
}

export interface DeviceInput extends Partial<DeviceDetails> {
  label: string
  hostname: string
  notes: string
  kind: DeviceKind
  ip: string
  /** Sent only when the person typed one. */
  ip6?: string
  mac: string
}

export async function createDevice(input: DeviceInput): Promise<Device> {
  const body = await api<{ device: Device }>("POST", "/api/devices", { body: input })
  return body.device
}

/** The fields to change; only the version is required. */
export interface DeviceChanges extends Partial<DeviceDetails> {
  label?: string
  notes?: string
  kind?: DeviceKind
  trusted?: boolean
  /** A group id, or 0 to remove the group. */
  groupId?: number
  version: number
}

export async function updateDevice(id: number, changes: DeviceChanges): Promise<Device> {
  const body = await api<{ device: Device }>("PATCH", `/api/devices/${id}`, { body: changes })
  return body.device
}

/** Makes the device `id` part of `into` and removes it. Both versions are the ones the person saw. */
export async function mergeDevice(id: number, version: number, into: Device): Promise<Device> {
  const body = await api<{ device: Device }>("POST", `/api/devices/${id}/merge`, {
    body: { intoId: into.id, version, intoVersion: into.version },
  })
  return body.device
}

export function deleteDevice(id: number): Promise<void> {
  return api("DELETE", `/api/devices/${id}`)
}

export interface LinkInput {
  aDeviceId: number
  aPort: string
  bDeviceId: number
  bPort: string
}

export async function createLink(input: LinkInput): Promise<Link> {
  const body = await api<{ link: Link }>("POST", "/api/links", { body: input })
  return body.link
}

/** Changes the ports of a link drawn by hand. A port that is left out stays as it is. */
export async function updateLink(
  id: number,
  ports: { aPort?: string; bPort?: string },
): Promise<Link> {
  const body = await api<{ link: Link }>("PATCH", `/api/links/${id}`, { body: ports })
  return body.link
}

export function deleteLink(id: number): Promise<void> {
  return api("DELETE", `/api/links/${id}`)
}

export async function listUsers(): Promise<User[]> {
  const body = await api<{ users: User[] }>("GET", "/api/users")
  return body.users
}

export async function createUser(input: {
  username: string
  role: Role
  password: string
}): Promise<User> {
  const body = await api<{ user: User }>("POST", "/api/users", { body: input })
  return body.user
}

export async function updateUser(
  id: number,
  changes: { role?: Role; disabled?: boolean },
): Promise<User> {
  const body = await api<{ user: User }>("PATCH", `/api/users/${id}`, { body: changes })
  return body.user
}

export function resetPassword(id: number, password: string): Promise<void> {
  return api("PUT", `/api/users/${id}/password`, { body: { password } })
}

export function deleteUser(id: number): Promise<void> {
  return api("DELETE", `/api/users/${id}`)
}

export interface AccessToken {
  id: number
  name: string
  prefix: string
  scope: "read" | "write"
  createdAt: string
  expiresAt: string
  lastUsedAt: string | null
  revoked: boolean
}

export async function listTokens(): Promise<AccessToken[]> {
  const body = await api<{ tokens: AccessToken[] }>("GET", "/api/tokens")
  return body.tokens
}

export function createToken(input: {
  name: string
  scope: "read" | "write"
  days: number
}): Promise<{ value: string; token: AccessToken }> {
  return api("POST", "/api/tokens", { body: input })
}

export function revokeToken(id: number): Promise<void> {
  return api("DELETE", `/api/tokens/${id}`)
}

export interface AuditEntry {
  id: number
  at: string
  userId: number | null
  username: string
  action: string
  entity: string
  entityId: string
  result: "ok" | "denied" | "error"
  ip: string
  detail: string
}

export interface AuditQuery {
  user?: string
  action?: string
  result?: string
  from?: string
  to?: string
  before?: number
  limit?: number
}

export async function listAudit(query: AuditQuery = {}): Promise<AuditEntry[]> {
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value !== undefined && value !== "") params.set(key, String(value))
  }
  const suffix = params.size > 0 ? `?${params.toString()}` : ""
  const body = await api<{ entries: AuditEntry[] }>("GET", `/api/audit${suffix}`)
  return body.entries
}

export interface UpdateRelease {
  tag: string
  version: string
  url: string
  notes: string
  publishedAt: string
}

export interface UpdateStatus {
  current: string
  latest: UpdateRelease | null
  available: boolean
  checking: boolean
  checkedAt: string
  error?: string
  releasesUrl: string
  changelogUrl: string
}

export interface HelperState {
  available: boolean
  /** idle, waiting, running, done, failed or rolled back. */
  state: string
  action: string
  message: string
  at: string | null
}

/** The last automatic update and how it ended: requested, ok, failed or rolled back. */
export interface AutoRecord {
  at: string
  from: string
  tag: string
  result: string
  message?: string
}

export interface AutoUpdateStatus {
  /** off, patch or minor. */
  mode: string
  /** The local time range an automatic update may start in, such as 03:00-05:00. */
  window: string
  /** A rollback paused automatic updates until a person resumes them. */
  paused: boolean
  pausedReason?: string
  last: AutoRecord | null
}

export interface VersionInfo {
  version: string
  update: UpdateStatus
  helper: HelperState
  /** Null when the service has no automatic updates. */
  auto: AutoUpdateStatus | null
}

export function getVersion(): Promise<VersionInfo> {
  return api<VersionInfo>("GET", "/api/version")
}

/** Lets automatic updates go on after a rollback paused them. */
export function resumeAutoUpdates(): Promise<VersionInfo> {
  return api<VersionInfo>("POST", "/api/update/auto/resume")
}

/** Asks GitHub now, which the server allows once in 30 seconds. */
export function checkForUpdate(): Promise<VersionInfo> {
  return api<VersionInfo>("POST", "/api/update/check")
}

/** Asks the helper to install the newest release. The service restarts when it is done. */
export function startUpdate(): Promise<VersionInfo> {
  return api<VersionInfo>("POST", "/api/update")
}

export function restartService(): Promise<VersionInfo> {
  return api<VersionInfo>("POST", "/api/system/restart")
}

export interface TotpStatus {
  enabled: boolean
  recoveryCodesLeft: number
}

export interface TotpSetup {
  secret: string
  uri: string
}

export const getTotpStatus = () => api<TotpStatus>("GET", "/api/auth/totp")
export const setupTotp = (password: string) =>
  api<TotpSetup>("POST", "/api/auth/totp/setup", { body: { password } })
export const enableTotp = (code: string) =>
  api<{ recoveryCodes: string[] }>("POST", "/api/auth/totp/enable", { body: { code } })
export const disableTotp = (password: string, code: string) =>
  api<void>("DELETE", "/api/auth/totp", { body: { password, code } })

export interface SessionInfo {
  id: string
  createdAt: string
  lastSeenAt: string
  ip: string
  userAgent: string
  current: boolean
}

export const listSessions = () => api<SessionInfo[]>("GET", "/api/auth/sessions")
export const endSession = (id: string) => api<void>("DELETE", `/api/auth/sessions/${id}`)
export const endOtherSessions = () => api<{ ended: number }>("DELETE", "/api/auth/sessions")

export interface ApiOperation {
  summary: string
  description: string
  "x-permission": string
  "x-token": boolean
  parameters?: { name: string; in: string; description?: string }[]
  requestBody?: { description: string }
  responses: Record<string, { description: string }>
}

export interface ApiDocument {
  info: { title: string; version: string }
  paths: Record<string, Record<string, ApiOperation>>
}

export const getApiDocument = () => api<ApiDocument>("GET", "/api/openapi.json")

export type HealthStatus = "ok" | "warn" | "fail"

export interface HealthCheck {
  id: string
  status: HealthStatus
  title: string
  detail: string
  fix: string
}

export interface HealthReport {
  checks: HealthCheck[]
  ranAt: string
  worst: HealthStatus
}

export const getHealth = () => api<HealthReport>("GET", "/api/health")
export const runHealth = () => api<HealthReport>("POST", "/api/health/run")

export interface BackupSummary {
  version: string
  createdAt: string
  schema: number
  devices: number
  users: number
}

/** The password as the server expects it in a header: UTF-8 bytes, base64 encoded. */
function confirmHeaders(password: string): Record<string, string> {
  let binary = ""
  for (const byte of new TextEncoder().encode(password)) binary += String.fromCharCode(byte)
  return { "X-Confirm-Password": btoa(binary) }
}

async function failFrom(response: Response): Promise<never> {
  if (response.status === 401) onUnauthorized?.()
  const detail = await errorDetail(response)
  throw new ApiError(response.status, detail.message, retryAfter(response), detail.rows)
}

/** Asks for the backup archive. The password is checked again by the server. */
export async function downloadBackup(password: string): Promise<{ blob: Blob; filename: string }> {
  let response: Response
  try {
    response = await fetch("/api/backup", {
      method: "GET",
      headers: confirmHeaders(password),
      credentials: "same-origin",
    })
  } catch {
    throw new ApiError(0, "Cannot reach the server")
  }
  if (!response.ok) return failFrom(response)
  const named = /filename="([^"]+)"/.exec(response.headers.get("Content-Disposition") ?? "")
  return { blob: await response.blob(), filename: named?.[1] ?? "netscribe-backup.tar.gz" }
}

/** Sends a backup to be checked and restored. 202 means the helper took it, not that it is done. */
export async function restoreBackup(file: File, password: string): Promise<BackupSummary> {
  const headers: Record<string, string> = {
    Accept: "application/json",
    "Content-Type": "application/gzip",
    ...confirmHeaders(password),
  }
  if (csrfToken) headers["X-CSRF-Token"] = csrfToken
  let response: Response
  try {
    response = await fetch("/api/backup/restore", {
      method: "POST",
      headers,
      credentials: "same-origin",
      body: file,
    })
  } catch {
    throw new ApiError(0, "Cannot reach the server")
  }
  if (!response.ok) return failFrom(response)
  return (await response.json()) as BackupSummary
}

export interface TlsStatus {
  enabled: boolean
  selfSigned: boolean
  subject: string
  names: string[]
  notBefore: string
  notAfter: string
  fingerprint: string
}

export interface TlsResult {
  subject: string
  names: string[]
  notAfter: string
  fingerprint: string
  /** The running service does not serve https from these files yet. */
  needRestart: boolean
}

export const getTls = () => api<TlsStatus>("GET", "/api/tls")

/** Makes a self-signed certificate. The password is checked again by the server. */
export async function makeSelfSigned(
  body: { names: string[]; days: number; replace: boolean },
  password: string,
): Promise<TlsResult> {
  const headers: Record<string, string> = {
    Accept: "application/json",
    "Content-Type": "application/json",
    ...confirmHeaders(password),
  }
  if (csrfToken) headers["X-CSRF-Token"] = csrfToken
  let response: Response
  try {
    response = await fetch("/api/tls/self-signed", {
      method: "POST",
      headers,
      credentials: "same-origin",
      body: JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, "Cannot reach the server")
  }
  if (!response.ok) return failFrom(response)
  return (await response.json()) as TlsResult
}

export type SettingType =
  "bool" | "int" | "duration" | "text" | "list" | "ports" | "enum" | "secrets"

export interface Setting {
  key: string
  label: string
  help: string
  type: SettingType
  /** A boolean, a number, text or a list of text. Null for secrets, which are never sent. */
  value: boolean | number | string | string[] | null
  default: string
  choices?: string[]
  /** A running service applies a change by itself. */
  hot: boolean
  /** Secrets: how many are set. */
  count?: number
}

export interface SettingsGroup {
  name: string
  hint: string
  settings: Setting[]
}

export interface SettingsSaved {
  saved: string[]
  needRestart: string[]
}

export async function getSettings(): Promise<SettingsGroup[]> {
  const data = await api<{ groups: SettingsGroup[] }>("GET", "/api/settings")
  return data.groups
}

export function saveSettings(changes: Record<string, unknown>): Promise<SettingsSaved> {
  return api<SettingsSaved>("PUT", "/api/settings", { body: { changes } })
}

export interface NotificationChannel {
  name: string
  type: "webhook" | "telegram" | "email" | "ntfy" | "gotify"
  /** The events the channel is sent. */
  events: string[]
}

/** What keeps alerts steady. It is written in the config file and only shown here. */
export interface NotificationRules {
  flapCount: number
  quietHours: string
  maintenance: { from: string; to: string; group: string }[]
}

export interface Notifications {
  channels: NotificationChannel[]
  rules: NotificationRules | null
}

/** The channels of the config. Addresses, tokens and passwords never come with them. */
export async function listNotifications(): Promise<Notifications> {
  const body = await api<{ channels: NotificationChannel[]; rules?: NotificationRules }>(
    "GET",
    "/api/notifications",
  )
  return { channels: body.channels, rules: body.rules ?? null }
}

export function testNotification(channel: string): Promise<void> {
  return api("POST", "/api/notifications/test", { body: { channel } })
}

export interface PresencePoint {
  scanId: number
  at: string
  online: boolean
  ip: string
}

export interface DeviceHistory {
  scans: number
  online: number
  /** Percent of the stored scans that saw the device, or null without scans. */
  uptime: number | null
  /** The addresses the device had, newest first. */
  ips: { ip: string; from: string; to: string }[]
  /** Runs of scans that did not see the device, newest first. `to` is null while it is away. */
  outages: { from: string; to: string | null }[]
  points: PresencePoint[]
}

export async function getDeviceHistory(id: number): Promise<DeviceHistory> {
  const body = await api<{ history: DeviceHistory }>("GET", `/api/devices/${id}/history`)
  return body.history
}

export interface Overview {
  devices: { total: number; online: number; offline: number; unknown: number; newThisWeek: number }
  risky: number
  lastScan: Scan | null
  recentScans: { total: number; failed: number }
  changes: Change[]
}

export async function getOverview(): Promise<Overview> {
  const body = await api<{ overview: Overview }>("GET", "/api/overview")
  return body.overview
}

export interface GroupRef {
  id: number
  name: string
  vlan: number | null
}

export interface Group extends GroupRef {
  description: string
  ranges: string[]
  deviceCount: number
  version: number
}

export interface GroupInput {
  name: string
  description: string
  /** A VLAN number from 1 to 4094, or null. On an edit, 0 removes it. */
  vlan: number | null
  ranges: string[]
}

export async function listGroups(): Promise<Group[]> {
  const body = await api<{ groups: Group[] }>("GET", "/api/groups")
  return body.groups
}

export async function createGroup(input: GroupInput): Promise<Group> {
  const body = await api<{ group: Group }>("POST", "/api/groups", { body: input })
  return body.group
}

export async function updateGroup(
  id: number,
  input: Partial<GroupInput> & { version: number },
): Promise<Group> {
  const body = await api<{ group: Group }>("PATCH", `/api/groups/${id}`, { body: input })
  return body.group
}

export function deleteGroup(id: number): Promise<void> {
  return api("DELETE", `/api/groups/${id}`)
}

export interface BulkChange {
  trusted?: boolean
  kind?: DeviceKind
  /** A group id, or 0 to remove the group. */
  groupId?: number
}

/** Changes every listed device or none. */
export async function bulkEdit(ids: number[], change: BulkChange): Promise<number> {
  const body = await api<{ updated: number }>("POST", "/api/devices/bulk", {
    body: { ids, ...change },
  })
  return body.updated
}

/** How many devices a CSV file creates; with `dryRun` it only checks the file. */
export async function importDevices(csv: string, dryRun: boolean): Promise<number> {
  const path = dryRun ? "/api/devices/import?dryRun=true" : "/api/devices/import"
  const body = await api<{ created?: number; wouldCreate?: number }>("POST", path, { csv })
  return (dryRun ? body.wouldCreate : body.created) ?? 0
}

export type FilterPage = "inventory" | "services" | "containers"

export interface SavedFilter {
  id: number
  page: FilterPage
  name: string
  /** A query string such as `status=offline&trust=unknown`. */
  query: string
  createdAt: string
}

export async function listFilters(page: FilterPage): Promise<SavedFilter[]> {
  const body = await api<{ filters: SavedFilter[] }>("GET", `/api/filters?page=${page}`)
  return body.filters
}

export async function createFilter(
  page: FilterPage,
  name: string,
  query: string,
): Promise<SavedFilter> {
  const body = await api<{ filter: SavedFilter }>("POST", "/api/filters", {
    body: { page, name, query },
  })
  return body.filter
}

export function deleteFilter(id: number): Promise<void> {
  return api("DELETE", `/api/filters/${id}`)
}

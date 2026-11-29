import { useId, useState } from "react"
import { ApiError, type DeviceDetails, type DeviceKind } from "@/api/client"
import { Alert } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { kindLabels } from "@/lib/topology"
import { t } from "@/i18n"

export interface DeviceFormValues {
  label: string
  hostname: string
  notes: string
  kind: DeviceKind
  ip: string
  /** Typed only in create mode; left out of the request while the field is untouched. */
  ip6?: string
  mac: string
  /** Only the details a person changed (all that are filled in, when creating). */
  details?: Partial<DeviceDetails>
}

interface DeviceFormProps {
  /** In edit mode the address cannot be changed: it belongs to the device that scans find. */
  mode: "create" | "edit"
  initial?: Partial<DeviceFormValues> & { allDetails?: Partial<DeviceDetails> }
  submitLabel: string
  onSubmit: (values: DeviceFormValues) => Promise<void>
  onCancel: () => void
  /** Shown when the save failed because someone else changed the device. */
  onReload?: () => void
}

const kinds = Object.keys(kindLabels) as DeviceKind[]
const maxLabel = 100
const maxNotes = 2000
const maxFields = 20

/** "a, B ,,c" is the tags a, b and c. The server lowers the case and sorts them. */
export function parseTags(text: string): string[] {
  return text
    .split(/[,;]/)
    .map((tag) => tag.trim())
    .filter((tag) => tag !== "")
}

function sameList(a: string[], b: string[]): boolean {
  return a.length === b.length && a.every((x, i) => x === b[i])
}

export function DeviceForm({
  mode,
  initial,
  submitLabel,
  onSubmit,
  onCancel,
  onReload,
}: DeviceFormProps) {
  const id = useId()
  const [values, setValues] = useState<DeviceFormValues>({
    label: initial?.label ?? "",
    hostname: initial?.hostname ?? "",
    notes: initial?.notes ?? "",
    kind: initial?.kind ?? "unknown",
    ip: initial?.ip ?? "",
    mac: initial?.mac ?? "",
  })
  const was = initial?.allDetails
  const [owner, setOwner] = useState(was?.owner ?? "")
  const [location, setLocation] = useState(was?.location ?? "")
  const [serial, setSerial] = useState(was?.serial ?? "")
  const [warranty, setWarranty] = useState(was?.warrantyUntil ?? "")
  const [tagsText, setTagsText] = useState((was?.tags ?? []).join(", "))
  const [fields, setFields] = useState(was?.fields ?? [])
  const [error, setError] = useState("")
  const [conflict, setConflict] = useState(false)
  const [saving, setSaving] = useState(false)

  const set = <K extends keyof DeviceFormValues>(key: K, value: DeviceFormValues[K]) =>
    setValues((v) => ({ ...v, [key]: value }))

  async function submit(event: React.SyntheticEvent) {
    event.preventDefault()
    setError("")
    setConflict(false)
    setSaving(true)
    try {
      // Only what changed goes into the request, so a form that left the details alone
      // never touches them.
      const details: Partial<DeviceDetails> = {}
      if (owner.trim() !== (was?.owner ?? "")) details.owner = owner.trim()
      if (location.trim() !== (was?.location ?? "")) details.location = location.trim()
      if (serial.trim() !== (was?.serial ?? "")) details.serial = serial.trim()
      if (warranty !== (was?.warrantyUntil ?? "")) details.warrantyUntil = warranty
      const tags = parseTags(tagsText)
      if (!sameList(tags, was?.tags ?? [])) details.tags = tags
      const kept = fields.filter((f) => f.name.trim() !== "" || f.value.trim() !== "")
      const before = was?.fields ?? []
      if (
        kept.length !== before.length ||
        kept.some((f, i) => f.name !== before[i]?.name || f.value !== before[i]?.value)
      ) {
        details.fields = kept.map((f) => ({ name: f.name.trim(), value: f.value.trim() }))
      }
      await onSubmit(Object.keys(details).length > 0 ? { ...values, details } : values)
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        setConflict(true)
        setError(mode === "edit" ? t("deviceForm.changedByOther") : t("deviceForm.alreadyExists"))
      } else if (e instanceof ApiError && e.status === 400) {
        setError(e.message)
      } else {
        setError(t("deviceForm.couldNotSave"))
      }
    } finally {
      setSaving(false)
    }
  }

  return (
    <form onSubmit={(e) => void submit(e)} className="flex flex-col gap-4" noValidate>
      {error ? (
        <Alert variant="destructive">
          <span>{error}</span>
          {conflict && mode === "edit" && onReload ? (
            <Button type="button" variant="outline" size="sm" className="mt-2" onClick={onReload}>
              {t("deviceForm.loadTheCurrentData")}
            </Button>
          ) : null}
        </Alert>
      ) : null}
      <div className="flex flex-col gap-2">
        <Label htmlFor={`${id}-label`}>{t("deviceForm.name")}</Label>
        <Input
          id={`${id}-label`}
          value={values.label}
          maxLength={maxLabel}
          onChange={(e) => set("label", e.target.value)}
        />
      </div>
      <div className="flex flex-col gap-2">
        <Label htmlFor={`${id}-kind`}>{t("deviceForm.kind")}</Label>
        <Select value={values.kind} onValueChange={(v) => set("kind", v as DeviceKind)}>
          <SelectTrigger id={`${id}-kind`}>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {kinds.map((k) => (
              <SelectItem key={k} value={k}>
                {kindLabels[k]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      {mode === "create" ? (
        <div className="flex flex-col gap-2">
          <Label htmlFor={`${id}-hostname`}>{t("deviceForm.hostname")}</Label>
          <Input
            id={`${id}-hostname`}
            value={values.hostname}
            maxLength={255}
            placeholder={t("deviceForm.optional")}
            onChange={(e) => set("hostname", e.target.value)}
          />
        </div>
      ) : null}
      {mode === "create" ? (
        <div className="grid grid-cols-2 gap-3">
          <div className="flex flex-col gap-2">
            <Label htmlFor={`${id}-ip`}>{t("deviceForm.ipAddress")}</Label>
            <Input
              id={`${id}-ip`}
              value={values.ip}
              inputMode="decimal"
              placeholder={t("deviceForm.optional")}
              onChange={(e) => set("ip", e.target.value)}
            />
          </div>
          <div className="flex flex-col gap-2">
            <Label htmlFor={`${id}-ip6`}>{t("deviceForm.ipv6Address")}</Label>
            <Input
              id={`${id}-ip6`}
              value={values.ip6 ?? ""}
              inputMode="text"
              placeholder={t("deviceForm.optional")}
              onChange={(e) => set("ip6", e.target.value)}
            />
          </div>
          <div className="flex flex-col gap-2">
            <Label htmlFor={`${id}-mac`}>{t("deviceForm.macAddress")}</Label>
            <Input
              id={`${id}-mac`}
              value={values.mac}
              placeholder={t("deviceForm.optional")}
              onChange={(e) => set("mac", e.target.value)}
            />
          </div>
        </div>
      ) : null}
      <div className="grid grid-cols-2 gap-3">
        <div className="flex flex-col gap-2">
          <Label htmlFor={`${id}-owner`}>{t("deviceForm.owner")}</Label>
          <Input
            id={`${id}-owner`}
            value={owner}
            maxLength={200}
            onChange={(e) => setOwner(e.target.value)}
          />
        </div>
        <div className="flex flex-col gap-2">
          <Label htmlFor={`${id}-location`}>{t("deviceForm.location")}</Label>
          <Input
            id={`${id}-location`}
            value={location}
            maxLength={200}
            onChange={(e) => setLocation(e.target.value)}
          />
        </div>
        <div className="flex flex-col gap-2">
          <Label htmlFor={`${id}-serial`}>{t("deviceForm.serial")}</Label>
          <Input
            id={`${id}-serial`}
            value={serial}
            maxLength={200}
            onChange={(e) => setSerial(e.target.value)}
          />
        </div>
        <div className="flex flex-col gap-2">
          <Label htmlFor={`${id}-warranty`}>{t("deviceForm.warrantyUntil")}</Label>
          <Input
            id={`${id}-warranty`}
            type="date"
            value={warranty}
            onChange={(e) => setWarranty(e.target.value)}
          />
        </div>
      </div>
      <div className="flex flex-col gap-2">
        <Label htmlFor={`${id}-tags`}>{t("deviceForm.tags")}</Label>
        <Input
          id={`${id}-tags`}
          value={tagsText}
          placeholder={t("deviceForm.tagsHint")}
          onChange={(e) => setTagsText(e.target.value)}
        />
      </div>
      <fieldset className="flex flex-col gap-2">
        <legend className="text-sm font-medium">{t("deviceForm.fields")}</legend>
        {fields.map((f, i) => (
          <div key={i} className="flex gap-2">
            <Input
              aria-label={t("deviceForm.fieldName")}
              placeholder={t("deviceForm.fieldName")}
              value={f.name}
              maxLength={100}
              onChange={(e) =>
                setFields((all) =>
                  all.map((x, j) => (j === i ? { ...x, name: e.target.value } : x)),
                )
              }
            />
            <Input
              aria-label={t("deviceForm.fieldValue")}
              placeholder={t("deviceForm.fieldValue")}
              value={f.value}
              maxLength={500}
              onChange={(e) =>
                setFields((all) =>
                  all.map((x, j) => (j === i ? { ...x, value: e.target.value } : x)),
                )
              }
            />
            <Button
              type="button"
              variant="outline"
              aria-label={t("deviceForm.removeField")}
              onClick={() => setFields((all) => all.filter((_, j) => j !== i))}
            >
              ×
            </Button>
          </div>
        ))}
        {fields.length < maxFields ? (
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="self-start"
            onClick={() => setFields((all) => [...all, { name: "", value: "" }])}
          >
            {t("deviceForm.addField")}
          </Button>
        ) : null}
      </fieldset>
      <div className="flex flex-col gap-2">
        <Label htmlFor={`${id}-notes`}>{t("deviceForm.notes")}</Label>
        <Textarea
          id={`${id}-notes`}
          value={values.notes}
          maxLength={maxNotes}
          onChange={(e) => set("notes", e.target.value)}
        />
      </div>
      <div className="flex justify-end gap-2">
        <Button type="button" variant="outline" onClick={onCancel}>
          {t("deviceForm.cancel")}
        </Button>
        <Button type="submit" disabled={saving}>
          {saving ? t("deviceForm.saving") : submitLabel}
        </Button>
      </div>
    </form>
  )
}

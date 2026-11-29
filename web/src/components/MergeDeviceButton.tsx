import { GitMerge } from "@phosphor-icons/react"
import { useState } from "react"
import { ApiError, listDevices, mergeDevice, type Device } from "@/api/client"
import { Button } from "@/components/ui/button"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { displayName } from "@/lib/topology"
import { t } from "@/i18n"

interface MergeDeviceButtonProps {
  device: Device
  /** Called with the device that took over, after the merge. */
  onMerged: (into: Device) => void
}

/** Merges the device into another one. The dialog says what moves before it is confirmed. */
export function MergeDeviceButton({ device, onMerged }: MergeDeviceButtonProps) {
  const [open, setOpen] = useState(false)
  const [others, setOthers] = useState<Device[] | null>(null)
  const [targetId, setTargetId] = useState("")
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)

  function show() {
    setOpen(true)
    setError("")
    setTargetId("")
    setOthers(null)
    listDevices({}).then(
      (all) => setOthers(all.filter((d) => d.id !== device.id)),
      () => setError(t("mergeDevice.couldNotLoad")),
    )
  }

  async function confirm() {
    const target = others?.find((d) => String(d.id) === targetId)
    if (!target) return
    setBusy(true)
    setError("")
    try {
      const merged = await mergeDevice(device.id, device.version, target)
      setOpen(false)
      onMerged(merged)
    } catch (e) {
      setError(
        e instanceof ApiError && e.status === 409
          ? t("mergeDevice.changed")
          : e instanceof ApiError && e.status === 400
            ? e.message
            : t("mergeDevice.failed"),
      )
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Button variant="outline" size="sm" onClick={show}>
        <GitMerge className="size-4" aria-hidden="true" />
        {t("mergeDevice.merge")}
      </Button>
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent>
          <AlertDialogTitle className="text-lg font-semibold">
            {t("mergeDevice.title", { name: displayName(device) })}
          </AlertDialogTitle>
          <AlertDialogDescription className="text-sm text-muted-foreground">
            {t("mergeDevice.moves")}
          </AlertDialogDescription>
          <label className="flex flex-col gap-2 text-sm">
            {t("mergeDevice.into")}
            <select
              className="h-9 rounded-lg border bg-input px-3 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
              value={targetId}
              disabled={others === null}
              onChange={(e) => setTargetId(e.target.value)}
            >
              <option value="">{t("mergeDevice.choose")}</option>
              {(others ?? []).map((d) => (
                <option key={d.id} value={String(d.id)}>
                  {displayName(d)}
                  {d.ip ? ` (${d.ip})` : ""}
                </option>
              ))}
            </select>
          </label>
          <p className="text-sm font-medium">{t("mergeDevice.noUndo")}</p>
          {error ? (
            <p role="alert" className="text-sm text-destructive">
              {error}
            </p>
          ) : null}
          <div className="flex justify-end gap-2">
            <AlertDialogCancel>{t("mergeDevice.cancel")}</AlertDialogCancel>
            <AlertDialogAction
              disabled={targetId === "" || busy}
              onClick={(e) => {
                e.preventDefault()
                void confirm()
              }}
            >
              {t("mergeDevice.merge")}
            </AlertDialogAction>
          </div>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

import { StopCircle } from "@phosphor-icons/react"
import { useState } from "react"
import { ApiError, cancelScan } from "@/api/client"
import { useSession } from "@/api/session"
import { Alert } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { can } from "@/lib/permissions"
import { t } from "@/i18n"

/** Stops the scan that runs. Only a person who may run scans sees it. */
export function CancelScanButton({ scanId }: { scanId: number }) {
  const { state: session } = useSession()
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)
  if (session.status !== "signedIn" || !can(session.session.permissions, "scans:run")) return null

  async function stop() {
    setBusy(true)
    setError("")
    try {
      await cancelScan(scanId)
    } catch (e) {
      // 409: the scan has just ended, which is what the person wanted anyway.
      if (!(e instanceof ApiError && e.status === 409)) setError(t("cancelScan.failed"))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <Button
        variant="outline"
        size="sm"
        className="self-start"
        disabled={busy}
        onClick={() => void stop()}
      >
        <StopCircle className="size-4" aria-hidden="true" />
        {t("cancelScan.cancel")}
      </Button>
      {error ? <Alert variant="destructive">{error}</Alert> : null}
    </div>
  )
}

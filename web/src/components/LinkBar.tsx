import { LinkBreak, PencilSimple } from "@phosphor-icons/react"
import { useState } from "react"
import { ApiError, deleteLink, updateLink, type Link } from "@/api/client"
import { Alert } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { t } from "@/i18n"

interface LinkBarProps {
  link: Link
  aName: string
  bName: string
  canEdit: boolean
  onDeleted: () => void
  /** Called after the ports were changed, so the page can load the link again. */
  onUpdated?: () => void
}

/** Shows the selected link, and lets a person with the right delete one drawn by hand. */
export function LinkBar({ link, aName, bName, canEdit, onDeleted, onUpdated }: LinkBarProps) {
  const [error, setError] = useState("")
  const [editing, setEditing] = useState(false)
  const [aPort, setAPort] = useState(link.aPort)
  const [bPort, setBPort] = useState(link.bPort)
  const manual = link.source === "manual"

  async function remove() {
    setError("")
    try {
      await deleteLink(link.id)
      onDeleted()
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        setError(t("linkBar.foundByScan"))
      } else {
        setError(t("linkBar.couldNotDelete"))
      }
    }
  }

  async function save() {
    setError("")
    try {
      await updateLink(link.id, { aPort: aPort.trim(), bPort: bPort.trim() })
      setEditing(false)
      onUpdated?.()
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        setError(t("linkBar.portsTaken"))
      } else {
        setError(t("linkBar.couldNotSave"))
      }
    }
  }

  return (
    <div className="surface flex flex-wrap items-center gap-3 px-4 py-2 text-sm">
      <span>
        {t(manual ? "linkBar.drawn" : "linkBar.found", {
          a: link.aPort ? `${aName} (${link.aPort})` : aName,
          b: link.bPort ? `${bName} (${link.bPort})` : bName,
          source: link.source,
        })}
      </span>
      {canEdit && manual && editing ? (
        <>
          <Input
            aria-label={t("linkBar.portOf", { name: aName })}
            className="w-32"
            maxLength={64}
            value={aPort}
            onChange={(e) => setAPort(e.target.value)}
          />
          <Input
            aria-label={t("linkBar.portOf", { name: bName })}
            className="w-32"
            maxLength={64}
            value={bPort}
            onChange={(e) => setBPort(e.target.value)}
          />
          <Button size="sm" onClick={() => void save()}>
            {t("linkBar.save")}
          </Button>
          <Button variant="outline" size="sm" onClick={() => setEditing(false)}>
            {t("linkBar.cancel")}
          </Button>
        </>
      ) : null}
      {canEdit && manual && !editing ? (
        <Button
          variant="outline"
          size="sm"
          onClick={() => {
            setAPort(link.aPort)
            setBPort(link.bPort)
            setEditing(true)
          }}
        >
          <PencilSimple className="size-4" aria-hidden="true" />
          {t("linkBar.editPorts")}
        </Button>
      ) : null}
      {canEdit && manual ? (
        <Button variant="outline" size="sm" onClick={() => void remove()}>
          <LinkBreak className="size-4" aria-hidden="true" />
          {t("linkBar.deleteLink")}
        </Button>
      ) : null}
      {error ? <Alert variant="destructive">{error}</Alert> : null}
    </div>
  )
}

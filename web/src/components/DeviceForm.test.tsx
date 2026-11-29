import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { ApiError } from "@/api/client"
import { DeviceForm, parseTags } from "@/components/DeviceForm"

function form(
  mode: "create" | "edit",
  onSubmit = vi.fn().mockResolvedValue(undefined),
  onReload?: () => void,
) {
  const onCancel = vi.fn()
  render(
    <DeviceForm
      mode={mode}
      initial={{ label: "old", notes: "n" }}
      submitLabel="Save"
      onSubmit={onSubmit}
      onCancel={onCancel}
      onReload={onReload}
    />,
  )
  return { onSubmit, onCancel }
}

describe("DeviceForm", () => {
  it("starts from the given values and submits what was typed", async () => {
    const { onSubmit } = form("create")
    expect(screen.getByLabelText("Name")).toHaveValue("old")
    await userEvent.type(screen.getByLabelText("Hostname"), "box")
    await userEvent.type(screen.getByLabelText("IP address"), "10.0.0.9")
    await userEvent.type(screen.getByLabelText("MAC address"), "aa:bb:cc:dd:ee:ff")
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(onSubmit).toHaveBeenCalledWith({
      label: "old",
      hostname: "box",
      notes: "n",
      kind: "unknown",
      ip: "10.0.0.9",
      mac: "aa:bb:cc:dd:ee:ff",
    })
  })

  it("sends the IPv6 address only when one was typed", async () => {
    const { onSubmit } = form("create")
    await userEvent.type(screen.getByLabelText("IPv6 address"), "fd00::9")
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ ip6: "fd00::9" }))
  })

  it("leaves the address and hostname out of the edit form", () => {
    form("edit")
    expect(screen.queryByLabelText("IP address")).not.toBeInTheDocument()
    expect(screen.queryByLabelText("IPv6 address")).not.toBeInTheDocument()
    expect(screen.queryByLabelText("Hostname")).not.toBeInTheDocument()
  })

  it("cancels without saving", async () => {
    const { onSubmit, onCancel } = form("edit")
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(onCancel).toHaveBeenCalled()
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it("offers to reload when someone else changed the device", async () => {
    const onReload = vi.fn()
    form("edit", vi.fn().mockRejectedValue(new ApiError(409, "conflict")), onReload)
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("Someone else changed this device")
    await userEvent.click(screen.getByRole("button", { name: "Load the current data" }))
    expect(onReload).toHaveBeenCalled()
  })

  it("says the address is taken when creating a duplicate", async () => {
    form("create", vi.fn().mockRejectedValue(new ApiError(409, "conflict")))
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("already exists")
    expect(screen.queryByRole("button", { name: "Load the current data" })).not.toBeInTheDocument()
  })

  it("shows the reason for a rejected value and a plain text for anything else", async () => {
    const onSubmit = vi
      .fn()
      .mockRejectedValueOnce(new ApiError(400, "ip is not an address"))
      .mockRejectedValueOnce(new Error("network"))
    form("create", onSubmit)
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("ip is not an address")
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(await screen.findByText(/could not be saved/)).toBeInTheDocument()
  })
})

describe("DeviceForm details", () => {
  it("splits the tags at commas and drops the blank ones", () => {
    expect(parseTags(" Core, lobby ,, a;b ")).toEqual(["Core", "lobby", "a", "b"])
    expect(parseTags("")).toEqual([])
  })

  it("sends the details a person filled in when creating", async () => {
    const { onSubmit } = form("create")
    await userEvent.type(screen.getByLabelText("Owner"), " Anna ")
    await userEvent.type(screen.getByLabelText("Tags"), "core, lobby")
    await userEvent.click(screen.getByRole("button", { name: "Add a field" }))
    await userEvent.type(screen.getByLabelText("Field name"), "VLAN")
    await userEvent.type(screen.getByLabelText("Value"), "10")
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(onSubmit).toHaveBeenCalledWith(
      expect.objectContaining({
        details: {
          owner: "Anna",
          tags: ["core", "lobby"],
          fields: [{ name: "VLAN", value: "10" }],
        },
      }),
    )
  })

  it("sends only what changed when editing, and an empty value clears a detail", async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined)
    render(
      <DeviceForm
        mode="edit"
        initial={{
          label: "old",
          allDetails: { owner: "Anna", location: "Rack 2", tags: ["core"], fields: [] },
        }}
        submitLabel="Save"
        onSubmit={onSubmit}
        onCancel={vi.fn()}
      />,
    )
    expect(screen.getByLabelText("Owner")).toHaveValue("Anna")
    expect(screen.getByLabelText("Tags")).toHaveValue("core")
    await userEvent.clear(screen.getByLabelText("Owner"))
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ details: { owner: "" } }))
  })

  it("leaves the details out of the values when nothing changed", async () => {
    const { onSubmit } = form("edit")
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(onSubmit.mock.calls[0]?.[0]).not.toHaveProperty("details")
  })
})

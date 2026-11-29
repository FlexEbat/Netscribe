import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import type { Device } from "@/api/client"
import { MergeDeviceButton } from "@/components/MergeDeviceButton"
import { json, mockFetch } from "@/test-utils"

function device(id: number, overrides: Partial<Device> = {}): Device {
  return {
    id,
    mac: "",
    ip: `192.168.1.${id}`,
    ip6: "",
    kindScore: 0,
    kindReasons: [],
    hostname: `host${id}`,
    vendor: "",
    kind: "host",
    description: "",
    source: "arp",
    online: true,
    manual: false,
    label: "",
    notes: "",
    osGuess: "",
    kindLocked: false,
    trusted: true,
    groupId: null,
    group: null,
    groupAuto: false,
    owner: "",
    location: "",
    serial: "",
    warrantyUntil: "",
    tags: [],
    fields: [],
    version: id + 1,
    firstSeenAt: "",
    lastSeenAt: "",
    x: 0,
    y: 0,
    ...overrides,
  }
}

describe("MergeDeviceButton", () => {
  it("lists the other devices, says what moves and sends both versions", async () => {
    const fetchMock = mockFetch({
      "GET /api/devices": () => json(200, { devices: [device(1), device(2), device(3)] }),
      "POST /api/devices/1/merge": () => json(200, { device: device(3) }),
    })
    const onMerged = vi.fn()
    render(<MergeDeviceButton device={device(1)} onMerged={onMerged} />)
    await userEvent.click(screen.getByRole("button", { name: "Merge" }))
    expect(screen.getByText("There is no undo.")).toBeInTheDocument()
    const select = await screen.findByRole("combobox")
    await vi.waitFor(() => expect(select).toBeEnabled())
    expect(screen.queryByRole("option", { name: /host1/ })).not.toBeInTheDocument()
    await userEvent.selectOptions(select, screen.getByRole("option", { name: /host3/ }))
    const buttons = screen.getAllByRole("button", { name: "Merge" })
    await userEvent.click(buttons[buttons.length - 1] as HTMLElement)
    await vi.waitFor(() => expect(onMerged).toHaveBeenCalled())
    const init = fetchMock.calls.find((c) => c.method === "POST")?.init
    expect(JSON.parse(String(init?.body))).toEqual({ intoId: 3, version: 2, intoVersion: 4 })
  })

  it("says so when one of the devices was changed by someone else", async () => {
    mockFetch({
      "GET /api/devices": () => json(200, { devices: [device(2)] }),
      "POST /api/devices/1/merge": () =>
        json(409, { error: "one of the devices was changed by someone else" }),
    })
    const onMerged = vi.fn()
    render(<MergeDeviceButton device={device(1)} onMerged={onMerged} />)
    await userEvent.click(screen.getByRole("button", { name: "Merge" }))
    const select = await screen.findByRole("combobox")
    await vi.waitFor(() => expect(select).toBeEnabled())
    await userEvent.selectOptions(select, screen.getByRole("option", { name: /host2/ }))
    const buttons = screen.getAllByRole("button", { name: "Merge" })
    await userEvent.click(buttons[buttons.length - 1] as HTMLElement)
    expect(await screen.findByRole("alert")).toHaveTextContent("changed by someone else")
    expect(onMerged).not.toHaveBeenCalled()
  })
})

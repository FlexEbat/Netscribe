import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { Link } from "@/api/client"
import { LinkBar } from "@/components/LinkBar"
import { json, mockFetch } from "@/test-utils"

const link = (over: Partial<Link> = {}): Link => ({
  id: 7,
  aDeviceId: 1,
  aPort: "eth0",
  bDeviceId: 2,
  bPort: "",
  source: "manual",
  lastSeenAt: "",
  ...over,
})

function bar(l: Link, canEdit = true) {
  const onDeleted = vi.fn()
  render(<LinkBar link={l} aName="router" bName="nas" canEdit={canEdit} onDeleted={onDeleted} />)
  return onDeleted
}

afterEach(() => vi.unstubAllGlobals())

describe("LinkBar", () => {
  it("names both ends, their ports and where the link came from", () => {
    bar(link({ bPort: "lan1" }))
    expect(screen.getByText(/router \(eth0\) to nas \(lan1\), drawn by hand/)).toBeInTheDocument()
  })

  it("offers no delete for a link a scan found", () => {
    bar(link({ source: "lldp" }))
    expect(screen.queryByRole("button", { name: "Delete link" })).not.toBeInTheDocument()
    expect(screen.getByText(/found by lldp/)).toBeInTheDocument()
  })

  it("hides delete from a person who may not edit", () => {
    bar(link(), false)
    expect(screen.queryByRole("button", { name: "Delete link" })).not.toBeInTheDocument()
  })

  it("deletes a hand-drawn link and tells the page", async () => {
    mockFetch({ "DELETE /api/links/7": () => json(204) })
    const onDeleted = bar(link())
    await userEvent.click(screen.getByRole("button", { name: "Delete link" }))
    await vi.waitFor(() => expect(onDeleted).toHaveBeenCalled())
  })

  it("explains a refusal because a scan owns the link", async () => {
    mockFetch({ "DELETE /api/links/7": () => json(409, { error: "link was found by a scan" }) })
    const onDeleted = bar(link())
    await userEvent.click(screen.getByRole("button", { name: "Delete link" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("found by a scan")
    expect(onDeleted).not.toHaveBeenCalled()
  })

  it("gives a plain message for any other failure", async () => {
    mockFetch({ "DELETE /api/links/7": () => json(500, { error: "boom" }) })
    bar(link())
    await userEvent.click(screen.getByRole("button", { name: "Delete link" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("could not be deleted")
  })
})

describe("LinkBar port editing", () => {
  it("saves new ports and tells the page", async () => {
    const fetchMock = mockFetch({
      "PATCH /api/links/7": () => json(200, { link: link({ aPort: "Gi1" }) }),
    })
    const onUpdated = vi.fn()
    render(
      <LinkBar
        link={link()}
        aName="router"
        bName="nas"
        canEdit
        onDeleted={vi.fn()}
        onUpdated={onUpdated}
      />,
    )
    await userEvent.click(screen.getByRole("button", { name: "Edit ports" }))
    const a = screen.getByLabelText("Port on router")
    await userEvent.clear(a)
    await userEvent.type(a, "Gi1")
    await userEvent.type(screen.getByLabelText("Port on nas"), "lan2")
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    await vi.waitFor(() => expect(onUpdated).toHaveBeenCalled())
    const init = fetchMock.calls.find((c) => c.method === "PATCH")?.init
    expect(JSON.parse(String(init?.body))).toEqual({ aPort: "Gi1", bPort: "lan2" })
  })

  it("says so when the ports belong to another link", async () => {
    mockFetch({ "PATCH /api/links/7": () => json(409, { error: "this link already exists" }) })
    render(<LinkBar link={link()} aName="router" bName="nas" canEdit onDeleted={vi.fn()} />)
    await userEvent.click(screen.getByRole("button", { name: "Edit ports" }))
    await userEvent.click(screen.getByRole("button", { name: "Save" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("already has these ports")
  })

  it("offers no editing for a link a scan found", () => {
    bar(link({ source: "lldp" }))
    expect(screen.queryByRole("button", { name: "Edit ports" })).not.toBeInTheDocument()
  })
})

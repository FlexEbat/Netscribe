import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { SessionProvider } from "@/api/session"
import { CancelScanButton } from "@/components/CancelScanButton"
import { json, makeUser, meBody, mockFetch } from "@/test-utils"

afterEach(() => vi.unstubAllGlobals())

function show(role: "admin" | "viewer", cancel: () => Response) {
  const mock = mockFetch({
    "GET /api/auth/me": () => json(200, meBody(makeUser({ role }))),
    "POST /api/scans/7/cancel": cancel,
  })
  render(
    <SessionProvider>
      <CancelScanButton scanId={7} />
    </SessionProvider>,
  )
  return mock
}

describe("CancelScanButton", () => {
  it("cancels the scan it was given", async () => {
    const mock = show("admin", () => json(202, { id: 7 }))
    await userEvent.click(await screen.findByRole("button", { name: "Cancel the scan" }))
    await vi.waitFor(() =>
      expect(mock.calls.some((c) => c.method === "POST" && c.path === "/api/scans/7/cancel")).toBe(
        true,
      ),
    )
    expect(screen.queryByRole("alert")).not.toBeInTheDocument()
  })

  it("is not an error when the scan has just ended", async () => {
    show("admin", () => json(409, { error: "the scan is not running" }))
    await userEvent.click(await screen.findByRole("button", { name: "Cancel the scan" }))
    await vi.waitFor(() =>
      expect(screen.getByRole("button", { name: "Cancel the scan" })).toBeEnabled(),
    )
    expect(screen.queryByRole("alert")).not.toBeInTheDocument()
  })

  it("says so when the scan could not be cancelled", async () => {
    show("admin", () => json(500, { error: "boom" }))
    await userEvent.click(await screen.findByRole("button", { name: "Cancel the scan" }))
    expect(await screen.findByRole("alert")).toHaveTextContent("could not be cancelled")
  })

  it("is hidden from a person who may not run scans", async () => {
    show("viewer", () => json(202, {}))
    await vi.waitFor(() => expect(screen.queryByRole("button")).not.toBeInTheDocument())
  })
})

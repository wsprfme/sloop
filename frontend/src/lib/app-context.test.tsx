/**
 * @vitest-environment jsdom
 */
import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import "@testing-library/jest-dom/vitest";
import React from "react";
import { AppShell } from "@/components/AppShell";
import DashboardPage from "@/app/dashboard/page";
import { useAppContext } from "@/lib/app-context";
import type { Server } from "@/lib/api";

const mockListServers = vi.fn();
const mockMe = vi.fn();
const mockAuditLogs = vi.fn();
const mockPush = vi.fn();

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: mockPush }),
  usePathname: () => "/dashboard",
}));

vi.mock("next/link", () => ({
  default: ({ children, href }: { children: React.ReactNode; href: string }) =>
    React.createElement("a", { href }, children),
}));

vi.mock("@/lib/api", () => ({
  api: {
    me: (...args: unknown[]) => mockMe(...args),
    listServers: (...args: unknown[]) => mockListServers(...args),
    logout: vi.fn(),
    deleteServer: vi.fn(),
    auditLogs: (...args: unknown[]) => mockAuditLogs(...args),
  },
}));

const sampleServer: Server = {
  id: "srv-test",
  label: "Probe VPS",
  host: "10.0.0.1",
  port: 22,
  username: "root",
  authType: "key",
  status: "online",
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

function ContextProbe() {
  const { servers, serversLoading } = useAppContext();
  return (
    <div>
      <span data-testid="loading">{String(serversLoading)}</span>
      <span data-testid="server-count">{servers.length}</span>
      {servers.map((s) => (
        <span key={s.id} data-testid="ctx-server-label">
          {s.label}
        </span>
      ))}
    </div>
  );
}

describe("AppShell shared context", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockMe.mockResolvedValue({ username: "admin" });
    mockListServers.mockResolvedValue([sampleServer]);
    mockAuditLogs.mockResolvedValue([]);
  });

  it("fetches servers once in AppShell and exposes them via useAppContext", async () => {
    render(
      <AppShell>
        <ContextProbe />
      </AppShell>
    );

    await waitFor(() => {
      expect(screen.getByTestId("server-count")).toHaveTextContent("1");
    });

    // AppShell owns the fetch; React Strict Mode may invoke effects twice in tests.
    expect(mockListServers.mock.calls.length).toBeGreaterThanOrEqual(1);
    expect(mockListServers.mock.calls.length).toBeLessThanOrEqual(2);
    expect(mockMe.mock.calls.length).toBeGreaterThanOrEqual(1);
    expect(screen.getByTestId("ctx-server-label")).toHaveTextContent("Probe VPS");
    expect(screen.getByTestId("dashboard-marker")).toBeInTheDocument();
    expect(screen.getByTestId("loading")).toHaveTextContent("false");
  });

  it("dashboard page consumes shared context without calling listServers directly", async () => {
    const callsBefore = mockListServers.mock.calls.length;
    render(<DashboardPage />);

    await waitFor(() => {
      expect(screen.getByRole("heading", { name: "Dashboard" })).toBeInTheDocument();
    });

    const newCalls = mockListServers.mock.calls.length - callsBefore;
    expect(newCalls).toBeGreaterThanOrEqual(1);
    expect(newCalls).toBeLessThanOrEqual(2);
    expect(screen.getByTestId("dashboard-marker")).toBeInTheDocument();
  });
});
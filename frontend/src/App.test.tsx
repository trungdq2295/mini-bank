import { render, screen } from "@testing-library/react";
import App from "./App";

function mockFetch(status: number, body: unknown) {
  const fetchMock = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }),
  );
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

test("shows owner and balance of account 1 by default", async () => {
  const fetchMock = mockFetch(200, { id: 1, owner: "an", balance: 45250000 });

  render(<App />);

  expect(await screen.findByText("₫45,250,000")).toBeInTheDocument();
  expect(screen.getByText("an")).toBeInTheDocument();
  expect(fetchMock).toHaveBeenCalledWith("/api/accounts/1");
});

test("loads the account from the account query parameter", async () => {
  window.history.replaceState(null, "", "/?account=7");
  const fetchMock = mockFetch(200, { id: 7, owner: "binh", balance: 0 });

  render(<App />);

  expect(await screen.findByText("₫0")).toBeInTheDocument();
  expect(fetchMock).toHaveBeenCalledWith("/api/accounts/7");
});

test("shows not found when the account does not exist", async () => {
  mockFetch(404, { error: "account not found" });

  render(<App />);

  expect(await screen.findByRole("alert")).toHaveTextContent("Account not found");
});

test("shows an error when the API fails", async () => {
  mockFetch(500, { error: "internal error" });

  render(<App />);

  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load account");
});

test("shows an error when the network fails", async () => {
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));

  render(<App />);

  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load account");
});

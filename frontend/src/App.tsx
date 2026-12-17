import { useEffect, useState } from "react";
import { formatVND } from "./format";

type Account = { id: number; owner: string; balance: number };

type State =
  | { kind: "loading" }
  | { kind: "loaded"; account: Account }
  | { kind: "error"; message: string };

function accountIdFromURL(): string {
  return new URLSearchParams(window.location.search).get("account") ?? "1";
}

const soon = ["Transfer", "Deposit", "Cards", "Statements", "Settings"];

export default function App() {
  const [state, setState] = useState<State>({ kind: "loading" });

  useEffect(() => {
    fetch(`/api/accounts/${accountIdFromURL()}`)
      .then(async (res) => {
        if (res.status === 404) {
          setState({ kind: "error", message: "Account not found" });
          return;
        }
        if (!res.ok) {
          setState({ kind: "error", message: "Could not load account" });
          return;
        }
        setState({ kind: "loaded", account: await res.json() });
      })
      .catch(() => setState({ kind: "error", message: "Could not load account" }));
  }, []);

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark" aria-hidden="true" />
          MiniBank
        </div>
        <nav className="nav">
          <a className="navlink active" href="/" aria-current="page">
            Overview
          </a>
          {soon.map((name) => (
            <span key={name} className="navlink disabled">
              {name} <span className="soon">Soon</span>
            </span>
          ))}
        </nav>
      </aside>

      <main className="main">
        <h1>Overview</h1>
        {state.kind === "loading" && <p className="muted">Loading account…</p>}
        {state.kind === "error" && (
          <p role="alert" className="alert">
            {state.message}
          </p>
        )}
        {state.kind === "loaded" && (
          <section className="balance-card" aria-label="Balance">
            <div className="balance-label">Total balance · Payment account</div>
            <div className="balance-amount">{formatVND(state.account.balance)}</div>
            <div className="balance-meta">
              <span>{state.account.owner}</span>
              <span aria-hidden="true">•</span>
              <span>Account #{state.account.id}</span>
            </div>
          </section>
        )}
      </main>
    </div>
  );
}

import { useState, type FormEvent, type KeyboardEvent } from "react";
import { postAgentQuery } from "../../api/client";

type MsgStatus = "sending" | "done" | "error";

interface ChatMessage {
  id: string;
  role: "user" | "assistant";
  text: string;
  status: MsgStatus;
  waiver?: boolean;
}

const DEMO_HINTS = [
  "¿Qué buses llevan detenidos más de 20 minutos?",
  "¿Dónde está el BUS-042?",
];

let seq = 0;
function nextId(): string {
  seq += 1;
  return `m-${Date.now()}-${seq}`;
}

export function ChatPanel() {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);

  async function send(question: string) {
    const q = question.trim();
    if (!q || busy) return;

    const userMsg: ChatMessage = {
      id: nextId(),
      role: "user",
      text: q,
      status: "done",
    };
    const pendingId = nextId();
    const pending: ChatMessage = {
      id: pendingId,
      role: "assistant",
      text: "Consultando…",
      status: "sending",
    };

    setMessages((prev) => [...prev, userMsg, pending]);
    setInput("");
    setBusy(true);

    const result = await postAgentQuery(q);

    setMessages((prev) =>
      prev.map((m) => {
        if (m.id !== pendingId) return m;
        if (result.ok) {
          return {
            ...m,
            text: result.data.answer,
            status: "done" as const,
          };
        }
        return {
          ...m,
          text: result.message,
          status: "error" as const,
          waiver: result.waiver,
        };
      }),
    );
    setBusy(false);
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    void send(input);
  }

  function onKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      void send(input);
    }
  }

  return (
    <section className="chat-panel">
      <header className="chat-panel__head">
        <h2>Agente</h2>
        <span className="muted">POST /v1/agent/query</span>
      </header>

      <div className="chat-hints">
        {DEMO_HINTS.map((h) => (
          <button
            key={h}
            type="button"
            className="chat-hint"
            disabled={busy}
            onClick={() => void send(h)}
          >
            {h}
          </button>
        ))}
      </div>

      <ul className="chat-thread" aria-live="polite">
        {messages.length === 0 && (
          <li className="chat-empty muted">
            Preguntá sobre la flota. Si el agente aún no está (501), verás el waiver LLM.
          </li>
        )}
        {messages.map((m) => (
          <li
            key={m.id}
            className={`chat-msg chat-msg--${m.role} chat-msg--${m.status}${
              m.waiver ? " chat-msg--waiver" : ""
            }`}
          >
            <span className="chat-msg__role">{m.role === "user" ? "Vos" : "Agente"}</span>
            {/* Texto plano — sin dangerouslySetInnerHTML (safe-codegen). */}
            <p className="chat-msg__text">{m.text}</p>
          </li>
        ))}
      </ul>

      <form className="chat-form" onSubmit={onSubmit}>
        <textarea
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={onKeyDown}
          rows={2}
          placeholder="Escribí una pregunta…"
          disabled={busy}
          aria-label="Pregunta al agente"
        />
        <button type="submit" disabled={busy || !input.trim()}>
          Enviar
        </button>
      </form>
    </section>
  );
}

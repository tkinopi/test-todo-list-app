import { revalidatePath } from "next/cache";

export default async function Page() {
  const tenantId = "demo";

  const res = await fetch("http://localhost:3000/api/todos", {
    headers: { "X-Tenant-ID": tenantId },
    cache: "no-store",
  });
  const todos = await res.json();

  async function add(formData: FormData) {
    "use server";
    const title = String(formData.get("title") || "").trim();
    if (!title) return;

    await fetch("http://localhost:3000/api/todos", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Tenant-ID": tenantId },
      body: JSON.stringify({ title }),
    });
    revalidatePath("/");
  }

  return (
    <main style={{ maxWidth: 720, margin: "40px auto", fontFamily: "system-ui" }}>
      <h1>Next.js(BFF) → gRPC → Go</h1>

      <form action={add} style={{ display: "flex", gap: 8, marginTop: 16 }}>
        <input name="title" placeholder="new todo" style={{ flex: 1, padding: 8 }} />
        <button type="submit" style={{ padding: "8px 12px" }}>
          Add
        </button>
      </form>

      <ul style={{ marginTop: 24 }}>
        {todos.map((t: any) => (
          <li key={t.id}>
            #{t.id} {t.done ? "✅" : "⬜️"} {t.title}
          </li>
        ))}
      </ul>

      <p style={{ marginTop: 24, opacity: 0.7 }}>
        Required header: <code>X-Tenant-ID</code>
      </p>
    </main>
  );
}

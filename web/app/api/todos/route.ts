import { createTodoClient } from "@/lib/grpc-client";

function getTenantId(req: Request): string {
  const t = req.headers.get("x-tenant-id");
  if (!t) throw new Error("missing X-Tenant-ID");
  return t;
}

export async function GET(req: Request) {
  let tenantId: string;
  try {
    tenantId = getTenantId(req);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : "unknown error";
    return new Response(message, { status: 400 });
  }

  const client = createTodoClient(tenantId);
  const res = await client.listTodos({});

  const todos = res.todos.map((t) => ({
    id: Number(t.id),
    tenant_id: t.tenantId,
    title: t.title,
    done: t.done,
    created_at: t.createdAt,
    updated_at: t.updatedAt,
  }));

  return Response.json(todos);
}

export async function POST(req: Request) {
  let tenantId: string;
  try {
    tenantId = getTenantId(req);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : "unknown error";
    return new Response(message, { status: 400 });
  }

  const body = await req.json().catch(() => null);
  const title = String(body?.title || "").trim();
  if (!title) return new Response("title required", { status: 400 });

  const client = createTodoClient(tenantId);
  const res = await client.createTodo({ title });

  const t = res.todo!;
  return Response.json(
    {
      id: Number(t.id),
      tenant_id: t.tenantId,
      title: t.title,
      done: t.done,
      created_at: t.createdAt,
      updated_at: t.updatedAt,
    },
    { status: 201 }
  );
}

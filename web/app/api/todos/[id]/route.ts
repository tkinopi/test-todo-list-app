import { createTodoClient } from "@/lib/grpc-client";

function getTenantId(req: Request): string {
  const t = req.headers.get("x-tenant-id");
  if (!t) throw new Error("missing X-Tenant-ID");
  return t;
}

export async function PATCH(req: Request, ctx: { params: Promise<{ id: string }> }) {
  let tenantId: string;
  try {
    tenantId = getTenantId(req);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : "unknown error";
    return new Response(message, { status: 400 });
  }

  const { id: idStr } = await ctx.params;
  const id = Number(idStr);
  if (!Number.isFinite(id) || id <= 0) return new Response("invalid id", { status: 400 });

  const body = await req.json().catch(() => null);

  const payload: { id: bigint; title?: string; done?: boolean } = { id: BigInt(id) };
  if (body?.title !== undefined) payload.title = String(body.title);
  if (body?.done !== undefined) payload.done = Boolean(body.done);

  const client = createTodoClient(tenantId);
  const res = await client.updateTodo(payload);

  const t = res.todo!;
  return Response.json({
    id: Number(t.id),
    tenant_id: t.tenantId,
    title: t.title,
    done: t.done,
    created_at: t.createdAt,
    updated_at: t.updatedAt,
  });
}

export async function DELETE(req: Request, ctx: { params: Promise<{ id: string }> }) {
  let tenantId: string;
  try {
    tenantId = getTenantId(req);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : "unknown error";
    return new Response(message, { status: 400 });
  }

  const { id: idStr } = await ctx.params;
  const id = Number(idStr);
  if (!Number.isFinite(id) || id <= 0) return new Response("invalid id", { status: 400 });

  const client = createTodoClient(tenantId);
  await client.deleteTodo({ id: BigInt(id) });

  return new Response(null, { status: 204 });
}

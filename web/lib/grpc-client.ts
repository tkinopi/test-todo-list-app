import { createPromiseClient } from "@connectrpc/connect";
import { createGrpcTransport } from "@connectrpc/connect-node";
import { TodoService } from "@/gen/todo/v1/todo_connect";

export function createTodoClient(tenantId: string) {
  const transport = createGrpcTransport({
    baseUrl: `http://${process.env.GRPC_API_ADDR || "api:50051"}`,
    httpVersion: "2",
    interceptors: [
      (next) => async (req) => {
        req.header.set("x-tenant-id", tenantId);
        return next(req);
      },
    ],
  });

  return createPromiseClient(TodoService, transport);
}

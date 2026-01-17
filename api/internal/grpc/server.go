package grpcsvc

import (
	"context"
	"time"

	todov1 "example.com/training/api/gen/todo/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TodoServer struct {
	todov1.UnimplementedTodoServiceServer
	DB *pgxpool.Pool
}

func NewTodoServer(db *pgxpool.Pool) *TodoServer {
	return &TodoServer{DB: db}
}

func (s *TodoServer) ListTodos(ctx context.Context, _ *todov1.ListTodosRequest) (*todov1.ListTodosResponse, error) {
	tenant := TenantID(ctx)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.DB.Query(ctx, `
		SELECT id, tenant_id, title, done, created_at, updated_at
		FROM todos
		WHERE tenant_id = $1
		ORDER BY id DESC
	`, tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "db query: %v", err)
	}
	defer rows.Close()

	out := &todov1.ListTodosResponse{}
	for rows.Next() {
		var (
			id int64
			tenantID, title string
			done bool
			createdAt, updatedAt time.Time
		)
		if err := rows.Scan(&id, &tenantID, &title, &done, &createdAt, &updatedAt); err != nil {
			return nil, status.Errorf(codes.Internal, "db scan: %v", err)
		}
		out.Todos = append(out.Todos, &todov1.Todo{
			Id:        id,
			TenantId:  tenantID,
			Title:     title,
			Done:      done,
			CreatedAt: createdAt.UTC().Format(time.RFC3339),
			UpdatedAt: updatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *TodoServer) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
	if req.GetTitle() == "" {
		return nil, status.Error(codes.InvalidArgument, "title required")
	}
	tenant := TenantID(ctx)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var (
		id int64
		tenantID, title string
		done bool
		createdAt, updatedAt time.Time
	)
	err := s.DB.QueryRow(ctx, `
		INSERT INTO todos (tenant_id, title, done)
		VALUES ($1, $2, false)
		RETURNING id, tenant_id, title, done, created_at, updated_at
	`, tenant, req.GetTitle()).Scan(&id, &tenantID, &title, &done, &createdAt, &updatedAt)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "db insert: %v", err)
	}

	return &todov1.CreateTodoResponse{
		Todo: &todov1.Todo{
			Id:        id,
			TenantId:  tenantID,
			Title:     title,
			Done:      done,
			CreatedAt: createdAt.UTC().Format(time.RFC3339),
			UpdatedAt: updatedAt.UTC().Format(time.RFC3339),
		},
	}, nil
}

func (s *TodoServer) UpdateTodo(ctx context.Context, req *todov1.UpdateTodoRequest) (*todov1.UpdateTodoResponse, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	tenant := TenantID(ctx)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// optional fields: nilのときは変更しない
	titlePtr := any(nil)
	if req.Title != nil {
		titlePtr = req.GetTitle()
	}
	donePtr := any(nil)
	if req.Done != nil {
		donePtr = req.GetDone()
	}

	var (
		id int64
		tenantID, title string
		done bool
		createdAt, updatedAt time.Time
	)

	err := s.DB.QueryRow(ctx, `
		UPDATE todos
		SET
		  title = COALESCE($1, title),
		  done  = COALESCE($2, done),
		  updated_at = NOW()
		WHERE tenant_id = $3 AND id = $4
		RETURNING id, tenant_id, title, done, created_at, updated_at
	`, titlePtr, donePtr, tenant, req.GetId()).Scan(&id, &tenantID, &title, &done, &createdAt, &updatedAt)

	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}

	return &todov1.UpdateTodoResponse{
		Todo: &todov1.Todo{
			Id:        id,
			TenantId:  tenantID,
			Title:     title,
			Done:      done,
			CreatedAt: createdAt.UTC().Format(time.RFC3339),
			UpdatedAt: updatedAt.UTC().Format(time.RFC3339),
		},
	}, nil
}

func (s *TodoServer) DeleteTodo(ctx context.Context, req *todov1.DeleteTodoRequest) (*todov1.DeleteTodoResponse, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	tenant := TenantID(ctx)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	ct, err := s.DB.Exec(ctx, `DELETE FROM todos WHERE tenant_id=$1 AND id=$2`, tenant, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "db delete: %v", err)
	}
	if ct.RowsAffected() == 0 {
		return nil, status.Error(codes.NotFound, "not found")
	}
	return &todov1.DeleteTodoResponse{}, nil
}

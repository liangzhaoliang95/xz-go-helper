package kratosmw

import (
	"context"
	"fmt"

	"github.com/liangzhaoliang95/xz-go-helper/support/database"
	"github.com/liangzhaoliang95/xz-go-helper/support/metadata"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

type serverMetadataKey struct{}

// NewServerContext creates a new context with client md attached.
func NewServerContext(ctx context.Context, md metadata.Metadata) context.Context {
	return context.WithValue(ctx, serverMetadataKey{}, md)
}

// FromServerContext returns the server metadata in ctx if it exists.
func FromServerContext(ctx context.Context) (metadata.Metadata, bool) {
	md, ok := ctx.Value(serverMetadataKey{}).(metadata.Metadata)
	return md, ok
}

type clientMetadataKey struct{}

// NewClientContext creates a new context with client md attached.
func NewClientContext(ctx context.Context, md metadata.Metadata) context.Context {
	return context.WithValue(ctx, clientMetadataKey{}, md)
}

// FromClientContext returns the client metadata in ctx if it exists.
func FromClientContext(ctx context.Context) (metadata.Metadata, bool) {
	md, ok := ctx.Value(clientMetadataKey{}).(metadata.Metadata)
	return md, ok
}

// AppendToClientContext returns a new context with the provided kv merged
// with any existing metadata in the context.
func AppendToClientContext(ctx context.Context, kv ...string) context.Context {
	if len(kv)%2 == 1 {
		panic(
			fmt.Sprintf(
				"metadata: AppendToClientContext got an odd number of input pairs for metadata: %d",
				len(kv),
			),
		)
	}
	md, _ := FromClientContext(ctx)
	md = md.Clone()
	for i := 0; i < len(kv); i += 2 {
		md.Set(kv[i], kv[i+1])
	}
	return NewClientContext(ctx, md)
}

// MergeToClientContext merge new metadata into ctx.
func MergeToClientContext(ctx context.Context, cmd metadata.Metadata) context.Context {
	md, _ := FromClientContext(ctx)
	md = md.Clone()
	for k, v := range cmd {
		md[k] = v
	}
	return NewClientContext(ctx, md)
}

// Server is middleware server-side metadata.
func ServerMetadata(opts ...metadata.Option) middleware.Middleware {
	options := &metadata.Options{
		Prefix: []string{"x-md-"}, // x-md-global-, x-md-local
	}
	for _, o := range opts {
		o(options)
	}
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (reply any, err error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			md := options.Md.Clone()
			header := tr.RequestHeader()
			for _, k := range header.Keys() {
				if options.HasPrefix(k) {
					md.Set(k, header.Get(k))
				}
			}
			ctx = NewServerContext(ctx, md)
			// 是否启用主库
			if md, ok := FromServerContext(ctx); ok {
				extra := md.Get(Context_Kratos_DBW)
				if extra == "true" {
					ctx = context.WithValue(
						ctx,
						database.Context_DBW,
						database.GetConnection().WithContext(ctx),
					)
				}
			}
			return handler(ctx, req)
		}
	}
}

// Client is middleware client-side metadata.
func ClientMetadata(opts ...metadata.Option) middleware.Middleware {
	options := &metadata.Options{
		Prefix: []string{"x-md-global-"},
	}
	for _, o := range opts {
		o(options)
	}
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (reply any, err error) {
			tr, ok := transport.FromClientContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			header := tr.RequestHeader()
			// x-md-local-
			for k, v := range options.Md {
				header.Set(k, v)
			}
			if md, ok := FromClientContext(ctx); ok {
				for k, v := range md {
					header.Set(k, v)
				}
			}
			// x-md-global-
			if md, ok := FromServerContext(ctx); ok {
				for k, v := range md {
					if options.HasPrefix(k) {
						header.Set(k, v)
					}
				}
			}
			return handler(ctx, req)
		}
	}
}

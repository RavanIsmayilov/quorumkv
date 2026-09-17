package pb

import (
	"context"

	"google.golang.org/grpc"
)

type KeyValueServiceServer interface {
	Put(context.Context, *PutRequest) (*PutResponse, error)
	Get(context.Context, *GetRequest) (*GetResponse, error)
	Delete(context.Context, *DeleteRequest) (*DeleteResponse, error)
	Exists(context.Context, *ExistsRequest) (*ExistsResponse, error)
	List(context.Context, *ListRequest) (*ListResponse, error)
	BatchGet(context.Context, *BatchGetRequest) (*BatchGetResponse, error)
	BatchMutate(context.Context, *BatchMutateRequest) (*BatchMutateResponse, error)
	CompareAndSwap(context.Context, *CompareAndSwapRequest) (*CompareAndSwapResponse, error)
	CompareAndDelete(context.Context, *CompareAndDeleteRequest) (*CompareAndDeleteResponse, error)
	Increment(context.Context, *IncrementRequest) (*IncrementResponse, error)
	TTL(context.Context, *TtlRequest) (*TtlResponse, error)
	Watch(*WatchRequest, KeyValueService_WatchServer) error
}

type KeyValueService_WatchServer interface {
	Send(*WatchResponse) error
	grpc.ServerStream
}

type keyValueServiceWatchServer struct {
	grpc.ServerStream
}

func (s *keyValueServiceWatchServer) Send(m *WatchResponse) error {
	return s.ServerStream.SendMsg(m)
}

func RegisterKeyValueServiceServer(s grpc.ServiceRegistrar, srv KeyValueServiceServer) {
	s.RegisterService(&keyValueServiceServiceDesc, srv)
}

func handlePut(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(PutRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).Put(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/Put"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).Put(ctx, req.(*PutRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleGet(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(GetRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).Get(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/Get"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).Get(ctx, req.(*GetRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleDelete(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(DeleteRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).Delete(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/Delete"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).Delete(ctx, req.(*DeleteRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleExists(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(ExistsRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).Exists(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/Exists"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).Exists(ctx, req.(*ExistsRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleList(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(ListRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).List(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/List"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).List(ctx, req.(*ListRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleBatchGet(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(BatchGetRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).BatchGet(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/BatchGet"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).BatchGet(ctx, req.(*BatchGetRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleBatchMutate(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(BatchMutateRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).BatchMutate(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/BatchMutate"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).BatchMutate(ctx, req.(*BatchMutateRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleCompareAndSwap(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(CompareAndSwapRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).CompareAndSwap(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/CompareAndSwap"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).CompareAndSwap(ctx, req.(*CompareAndSwapRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleCompareAndDelete(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(CompareAndDeleteRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).CompareAndDelete(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/CompareAndDelete"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).CompareAndDelete(ctx, req.(*CompareAndDeleteRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleIncrement(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(IncrementRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).Increment(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/Increment"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).Increment(ctx, req.(*IncrementRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleTTL(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(TtlRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KeyValueServiceServer).TTL(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.KeyValueService/TTL"}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(KeyValueServiceServer).TTL(ctx, req.(*TtlRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func handleWatch(srv any, stream grpc.ServerStream) error {
	req := new(WatchRequest)
	if err := stream.RecvMsg(req); err != nil {
		return err
	}
	return srv.(KeyValueServiceServer).Watch(req, &keyValueServiceWatchServer{stream})
}

var keyValueServiceServiceDesc = grpc.ServiceDesc{
	ServiceName: "quorumkv.v1.KeyValueService",
	HandlerType: (*KeyValueServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Put", Handler: handlePut},
		{MethodName: "Get", Handler: handleGet},
		{MethodName: "Delete", Handler: handleDelete},
		{MethodName: "Exists", Handler: handleExists},
		{MethodName: "List", Handler: handleList},
		{MethodName: "BatchGet", Handler: handleBatchGet},
		{MethodName: "BatchMutate", Handler: handleBatchMutate},
		{MethodName: "CompareAndSwap", Handler: handleCompareAndSwap},
		{MethodName: "CompareAndDelete", Handler: handleCompareAndDelete},
		{MethodName: "Increment", Handler: handleIncrement},
		{MethodName: "TTL", Handler: handleTTL},
	},
	Streams: []grpc.StreamDesc{
		{StreamName: "Watch", Handler: handleWatch, ServerStreams: true},
	},
}

type KeyValueServiceClient interface {
	Put(ctx context.Context, in *PutRequest, opts ...grpc.CallOption) (*PutResponse, error)
	Get(ctx context.Context, in *GetRequest, opts ...grpc.CallOption) (*GetResponse, error)
	Delete(ctx context.Context, in *DeleteRequest, opts ...grpc.CallOption) (*DeleteResponse, error)
	Exists(ctx context.Context, in *ExistsRequest, opts ...grpc.CallOption) (*ExistsResponse, error)
	List(ctx context.Context, in *ListRequest, opts ...grpc.CallOption) (*ListResponse, error)
	BatchGet(ctx context.Context, in *BatchGetRequest, opts ...grpc.CallOption) (*BatchGetResponse, error)
	BatchMutate(ctx context.Context, in *BatchMutateRequest, opts ...grpc.CallOption) (*BatchMutateResponse, error)
	CompareAndSwap(ctx context.Context, in *CompareAndSwapRequest, opts ...grpc.CallOption) (*CompareAndSwapResponse, error)
	CompareAndDelete(ctx context.Context, in *CompareAndDeleteRequest, opts ...grpc.CallOption) (*CompareAndDeleteResponse, error)
	Increment(ctx context.Context, in *IncrementRequest, opts ...grpc.CallOption) (*IncrementResponse, error)
	TTL(ctx context.Context, in *TtlRequest, opts ...grpc.CallOption) (*TtlResponse, error)
	Watch(ctx context.Context, in *WatchRequest, opts ...grpc.CallOption) (KeyValueService_WatchClient, error)
}

type keyValueServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewKeyValueServiceClient(cc grpc.ClientConnInterface) KeyValueServiceClient {
	return &keyValueServiceClient{cc}
}

func (c *keyValueServiceClient) Put(ctx context.Context, in *PutRequest, opts ...grpc.CallOption) (*PutResponse, error) {
	out := new(PutResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/Put", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) Get(ctx context.Context, in *GetRequest, opts ...grpc.CallOption) (*GetResponse, error) {
	out := new(GetResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/Get", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) Delete(ctx context.Context, in *DeleteRequest, opts ...grpc.CallOption) (*DeleteResponse, error) {
	out := new(DeleteResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/Delete", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) Exists(ctx context.Context, in *ExistsRequest, opts ...grpc.CallOption) (*ExistsResponse, error) {
	out := new(ExistsResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/Exists", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) List(ctx context.Context, in *ListRequest, opts ...grpc.CallOption) (*ListResponse, error) {
	out := new(ListResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/List", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) BatchGet(ctx context.Context, in *BatchGetRequest, opts ...grpc.CallOption) (*BatchGetResponse, error) {
	out := new(BatchGetResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/BatchGet", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) BatchMutate(ctx context.Context, in *BatchMutateRequest, opts ...grpc.CallOption) (*BatchMutateResponse, error) {
	out := new(BatchMutateResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/BatchMutate", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) CompareAndSwap(ctx context.Context, in *CompareAndSwapRequest, opts ...grpc.CallOption) (*CompareAndSwapResponse, error) {
	out := new(CompareAndSwapResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/CompareAndSwap", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) CompareAndDelete(ctx context.Context, in *CompareAndDeleteRequest, opts ...grpc.CallOption) (*CompareAndDeleteResponse, error) {
	out := new(CompareAndDeleteResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/CompareAndDelete", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) Increment(ctx context.Context, in *IncrementRequest, opts ...grpc.CallOption) (*IncrementResponse, error) {
	out := new(IncrementResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/Increment", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *keyValueServiceClient) TTL(ctx context.Context, in *TtlRequest, opts ...grpc.CallOption) (*TtlResponse, error) {
	out := new(TtlResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.KeyValueService/TTL", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

type KeyValueService_WatchClient interface {
	Recv() (*WatchResponse, error)
	grpc.ClientStream
}

type keyValueServiceWatchClient struct {
	grpc.ClientStream
}

func (c *keyValueServiceWatchClient) Recv() (*WatchResponse, error) {
	m := new(WatchResponse)
	if err := c.ClientStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *keyValueServiceClient) Watch(ctx context.Context, in *WatchRequest, opts ...grpc.CallOption) (KeyValueService_WatchClient, error) {
	stream, err := c.cc.NewStream(ctx, &keyValueServiceServiceDesc.Streams[0], "/quorumkv.v1.KeyValueService/Watch", opts...)
	if err != nil {
		return nil, err
	}
	watchClient := &keyValueServiceWatchClient{stream}
	if err := watchClient.SendMsg(in); err != nil {
		return nil, err
	}
	if err := watchClient.CloseSend(); err != nil {
		return nil, err
	}
	return watchClient, nil
}

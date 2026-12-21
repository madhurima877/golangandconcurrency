package grpcServer

import (
	"context"
	"errors"
	"url-shortener/internal/statspb"
	"url-shortener/internal/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	statspb.UnimplementedStatsServer
	store *store.Store
}

func New(s *store.Store) *Server {
	return &Server{store: s}
}
func (s *Server) GetStats(ctx context.Context, req *statspb.GetStatsRequest) (*statspb.GetStatsResponse, error) {
	url, err := s.store.Get(ctx, req.GetCode())
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "code not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "could not read url")
	}
	clicks, err := s.store.Clicks(ctx, req.GetCode())
	if err != nil {
		return nil, status.Error(codes.Internal, "could not read clicks")
	}
	return &statspb.GetStatsResponse{
		Code:   req.GetCode(),
		Url:    url,
		Clicks: clicks,
	}, nil
}

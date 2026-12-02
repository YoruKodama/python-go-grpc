package api

import (
    "context"
    "math/rand"
)

type Server struct { UnimplementedDiceServiceServer }

func (s *Server) RollDie(ctx context.Context, req *RollDieRequest) (*RollDieResponse, error) {
    // Package-level rand.Intn is safe for concurrent calls.
    return &RollDieResponse{Value: int32(rand.Intn(6) + 1)}, nil
}

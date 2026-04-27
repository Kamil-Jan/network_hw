package grpc

import (
	"context"
	"fmt"

	"network_hw/backend/storage"
	pb "network_hw/proto"
)

type NoteServer struct {
	pb.UnimplementedNoteServiceServer
	store *storage.ShardedStorage
}

func NewNoteServer(store *storage.ShardedStorage) *NoteServer {
	return &NoteServer{store: store}
}

func (s *NoteServer) AddNote(ctx context.Context, req *pb.AddNoteRequest) (*pb.NoteResponse, error) {
	note, err := s.store.AddNote(req.Title, req.Description)
	if err != nil {
		return nil, fmt.Errorf("failed to add note: %v", err)
	}
	return &pb.NoteResponse{Note: note}, nil
}

func (s *NoteServer) DeleteNote(ctx context.Context, req *pb.DeleteNoteRequest) (*pb.EmptyResponse, error) {
	err := s.store.DeleteNote(req.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete note: %v", err)
	}
	return &pb.EmptyResponse{}, nil
}

func (s *NoteServer) ListNotes(ctx context.Context, req *pb.EmptyRequest) (*pb.ListNotesResponse, error) {
	notes, err := s.store.ListNotes()
	if err != nil {
		return nil, fmt.Errorf("failed to list notes: %v", err)
	}
	return &pb.ListNotesResponse{Notes: notes}, nil
}

func (s *NoteServer) GetNote(ctx context.Context, req *pb.GetNoteRequest) (*pb.NoteResponse, error) {
	note, err := s.store.GetNote(req.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to get note: %v", err)
	}
	return &pb.NoteResponse{Note: note}, nil
}

func (s *NoteServer) UpdateNote(ctx context.Context, req *pb.UpdateNoteRequest) (*pb.NoteResponse, error) {
	note, err := s.store.UpdateNote(req.Id, req.Description)
	if err != nil {
		return nil, fmt.Errorf("failed to update note: %v", err)
	}
	return &pb.NoteResponse{Note: note}, nil
}

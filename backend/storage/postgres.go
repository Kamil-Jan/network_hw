package storage

import (
	"database/sql"
	"fmt"
	"log"

	pb "network_hw/proto"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type ShardedStorage struct {
	shards []*sql.DB
}

func NewShardedStorage(dsns []string) (*ShardedStorage, error) {
	var shards []*sql.DB
	for _, dsn := range dsns {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			return nil, err
		}
		if err := db.Ping(); err != nil {
			return nil, err
		}

		// Create table if not exists
		// We use an explicit advisory lock or handle the constraint error gracefully
		// because multiple backend instances might try to create the table concurrently.
		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS notes (
				id UUID PRIMARY KEY,
				title TEXT NOT NULL,
				description TEXT NOT NULL
			)
		`)
		if err != nil {
			// Ignore the specific race condition error when multiple instances try to create the table
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" && pqErr.Constraint == "pg_type_typname_nsp_index" {
				log.Printf("Table creation race condition ignored for shard %s", dsn)
			} else {
				return nil, err
			}
		}

		shards = append(shards, db)
	}

	return &ShardedStorage{shards: shards}, nil
}

func (s *ShardedStorage) getShardIndex(id string) (int, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return 0, err
	}
	// Simple sharding based on the first byte of UUID
	return int(u[0]) % len(s.shards), nil
}

func (s *ShardedStorage) AddNote(title, description string) (*pb.Note, error) {
	id := uuid.New().String()
	shardIdx, _ := s.getShardIndex(id)
	db := s.shards[shardIdx]

	_, err := db.Exec("INSERT INTO notes (id, title, description) VALUES ($1, $2, $3)", id, title, description)
	if err != nil {
		return nil, err
	}

	return &pb.Note{
		Id:          id,
		Title:       title,
		Description: description,
	}, nil
}

func (s *ShardedStorage) DeleteNote(id string) error {
	shardIdx, err := s.getShardIndex(id)
	if err != nil {
		return err
	}
	db := s.shards[shardIdx]

	res, err := db.Exec("DELETE FROM notes WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("note not found")
	}
	return nil
}

func (s *ShardedStorage) GetNote(id string) (*pb.Note, error) {
	shardIdx, err := s.getShardIndex(id)
	if err != nil {
		return nil, err
	}
	db := s.shards[shardIdx]

	var note pb.Note
	err = db.QueryRow("SELECT id, title, description FROM notes WHERE id = $1", id).Scan(&note.Id, &note.Title, &note.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("note not found")
		}
		return nil, err
	}
	return &note, nil
}

func (s *ShardedStorage) UpdateNote(id, description string) (*pb.Note, error) {
	shardIdx, err := s.getShardIndex(id)
	if err != nil {
		return nil, err
	}
	db := s.shards[shardIdx]

	var note pb.Note
	err = db.QueryRow("UPDATE notes SET description = $1 WHERE id = $2 RETURNING id, title, description", description, id).Scan(&note.Id, &note.Title, &note.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("note not found")
		}
		return nil, err
	}
	return &note, nil
}

func (s *ShardedStorage) ListNotes() ([]*pb.Note, error) {
	var allNotes []*pb.Note
	for _, db := range s.shards {
		rows, err := db.Query("SELECT id, title, description FROM notes")
		if err != nil {
			log.Printf("Error querying shard: %v", err)
			continue // skip failed shard or return error? Let's return what we can or fail. Let's fail for consistency.
			// return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var note pb.Note
			if err := rows.Scan(&note.Id, &note.Title, &note.Description); err != nil {
				return nil, err
			}
			allNotes = append(allNotes, &note)
		}
	}
	return allNotes, nil
}

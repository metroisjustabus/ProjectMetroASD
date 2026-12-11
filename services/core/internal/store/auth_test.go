package store

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestConcurrentAccountCreationPreservesOneAccount(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	email := "passenger@example.test"
	now := time.Now()
	var attempts sync.WaitGroup

	for i := 0; i < 8; i++ {
		attempts.Add(1)
		go func(i int) {
			defer attempts.Done()
			id := fmt.Sprintf("fixture-%d", i)
			if err := db.CreateUser(ctx, User{ID: id, Email: email, PasswordHash: id, Role: RolePassenger}, now); err != nil {
				t.Error(err)
			}
		}(i)
	}
	attempts.Wait()
	created, err := db.UserByEmail(ctx, email)
	if err != nil || created.ID != created.PasswordHash {
		t.Fatalf("unexpected account after concurrent creation: %v", err)
	}
	if err := db.CreateUser(ctx, User{ID: "staff", Email: email, PasswordHash: "other", Role: RoleStaff}, now); err != nil {
		t.Fatal(err)
	}
	after, err := db.UserByEmail(ctx, email)
	if err != nil || after != created || after.Role != RolePassenger {
		t.Fatal("duplicate account provisioning changed the existing account")
	}
}

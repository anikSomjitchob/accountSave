package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/anikSomjitchob/accountSave/internal/model"
	"github.com/anikSomjitchob/accountSave/internal/service"
)

// Mock repository
type mockPersonRepo struct {
	insertFunc func(ctx context.Context, p *model.Person) (int, error)
	getFunc    func(ctx context.Context, id int) (*model.Person, error)
	listFunc   func(ctx context.Context) ([]model.Person, error)
}

func (m *mockPersonRepo) Insert(ctx context.Context, p *model.Person) (int, error) {
	return m.insertFunc(ctx, p)
}

func (m *mockPersonRepo) GetByID(ctx context.Context, id int) (*model.Person, error) {
	return m.getFunc(ctx, id)
}

func (m *mockPersonRepo) List(ctx context.Context) ([]model.Person, error) {
	return m.listFunc(ctx)
}

func TestPersonService_Create(t *testing.T) {
	mockRepo := &mockPersonRepo{
		insertFunc: func(ctx context.Context, p *model.Person) (int, error) {
			return 1, nil
		},
	}
	svc := service.NewPersonService(mockRepo)

	id, err := svc.Create(context.Background(), &model.Person{FirstName: "John"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Fatalf("expected id 1, got %d", id)
	}
}

func TestPersonService_Get(t *testing.T) {
	birth := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	mockRepo := &mockPersonRepo{
		getFunc: func(ctx context.Context, id int) (*model.Person, error) {
			if id == 1 {
				return &model.Person{ID: 1, FirstName: "John", BirthDate: birth}, nil
			}
			return nil, errors.New("not found")
		},
	}
	svc := service.NewPersonService(mockRepo)

	p, err := svc.Get(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.FirstName != "John" {
		t.Errorf("expected name John, got %s", p.FirstName)
	}
	expectedAge := service.CalcAge(birth, time.Now())
	if p.Age != expectedAge {
		t.Errorf("expected age %d, got %d", expectedAge, p.Age)
	}

	_, err = svc.Get(context.Background(), 2)
	if err == nil {
		t.Fatal("expected error for missing person, got nil")
	}
}

func TestPersonService_List(t *testing.T) {
	birth := time.Date(1990, 5, 20, 0, 0, 0, 0, time.UTC)
	mockRepo := &mockPersonRepo{
		listFunc: func(ctx context.Context) ([]model.Person, error) {
			return []model.Person{
				{ID: 1, FirstName: "Alice", BirthDate: birth},
				{ID: 2, FirstName: "Bob", BirthDate: birth},
			}, nil
		},
	}
	svc := service.NewPersonService(mockRepo)

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 persons, got %d", len(list))
	}
	for _, p := range list {
		if p.Age != service.CalcAge(birth, time.Now()) {
			t.Errorf("expected age %d, got %d", service.CalcAge(birth, time.Now()), p.Age)
		}
	}
}

package service

import (
	"context"
	"time"

	"github.com/anikSomjitchob/accountSave/internal/model"
	"github.com/anikSomjitchob/accountSave/internal/repository"
)

type PersonService interface {
	Create(ctx context.Context, p *model.Person) (int, error)
	Get(ctx context.Context, id int) (*PersonWithAge, error)
	List(ctx context.Context) ([]PersonWithAge, error)
}

type personService struct {
	repo repository.PersonRepository
}

func NewPersonService(r repository.PersonRepository) PersonService {
	return &personService{repo: r}
}

type PersonWithAge struct {
	model.Person
	Age int `json:"age"`
}

func (s *personService) Create(ctx context.Context, p *model.Person) (int, error) {
	return s.repo.Insert(ctx, p)
}

func (s *personService) Get(ctx context.Context, id int) (*PersonWithAge, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	age := CalcAge(p.BirthDate, time.Now())
	return &PersonWithAge{Person: *p, Age: age}, nil
}

func (s *personService) List(ctx context.Context) ([]PersonWithAge, error) {
	ps, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PersonWithAge, 0, len(ps))
	now := time.Now()
	for _, p := range ps {
		out = append(out, PersonWithAge{Person: p, Age: CalcAge(p.BirthDate, now)})
	}
	return out, nil
}

func CalcAge(b, now time.Time) int {
	y := now.Year() - b.Year()
	if now.YearDay() < b.YearDay() {
		y--
	}
	return y
}

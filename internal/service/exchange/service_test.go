package service

import (
	"testing"

	"github.com/golang/mock/gomock"
)

type mocks struct {
	ExchangeRepository *MockexchangeRepository
	UserRepository     *MockuserRepository
}

func CreateMocks(t *testing.T) (*service, *mocks, func()) {
	ctrl := gomock.NewController(t)
	m := &mocks{
		ExchangeRepository: NewMockexchangeRepository(ctrl),
		UserRepository:     NewMockuserRepository(ctrl),
	}
	s := New(m.ExchangeRepository, m.UserRepository)
	return s, m, func() {
		ctrl.Finish()
	}
}

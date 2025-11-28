package user

import (
	"github.com/golang/mock/gomock"
	"testing"
)

type mocks struct {
	UserService     *MockuserService
	ExchangeService *MockexchangeService
}

func CreateMocks(t *testing.T) (*handler, *mocks, func()) {
	ctrl := gomock.NewController(t)
	m := &mocks{
		UserService:     NewMockuserService(ctrl),
		ExchangeService: NewMockexchangeService(ctrl),
	}
	s := New(m.UserService, m.ExchangeService)
	return s, m, func() {
		ctrl.Finish()
	}
}

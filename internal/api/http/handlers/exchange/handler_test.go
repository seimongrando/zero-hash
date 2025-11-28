package exchange

import (
	"testing"

	"github.com/golang/mock/gomock"
)

type mocks struct {
	Service *Mockservice
}

func CreateMocks(t *testing.T) (*handler, *mocks, func()) {
	ctrl := gomock.NewController(t)
	m := &mocks{
		Service: NewMockservice(ctrl),
	}
	s := New(m.Service)
	return s, m, func() {
		ctrl.Finish()
	}
}

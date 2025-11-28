package service

type service struct {
	repository repository
}

// New creates a new service reference
func New(repository repository) *service {
	return &service{
		repository: repository,
	}
}

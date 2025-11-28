package service

type service struct {
	exchangeRepository exchangeRepository
	userRepository     userRepository
}

// New creates a new service reference
func New(repository exchangeRepository, userRepository userRepository) *service {
	return &service{
		exchangeRepository: repository,
		userRepository:     userRepository,
	}
}

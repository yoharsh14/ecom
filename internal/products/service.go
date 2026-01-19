package products

type Service interface {
}

type svc struct {
	// repository
}

func NewService() Service {
	return &svc{}
}

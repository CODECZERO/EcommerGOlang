package product

import (
	"context"
	project1 "github.com/CODECZERO/project1/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]project1.Product,error)
	FindProductById(ctx context.Context,id int64) (project1.Product,error)
	CreateProduct(ctx context.Context,iteam_name string, price_in_centers int32, quantity int32) (project1.Product,error)
	
}

type svc struct{
	repo project1.Querier
}

func NewService(repo project1.Querier) Service{
	return &svc{repo: repo}
}


func (s * svc) ListProducts(ctx context.Context) ([]project1.Product,error){
	return s.repo.ListProducts(ctx)
}

func (s *svc) FindProductById(ctx context.Context,id int64) (project1.Product,error){
	return s.repo.FindProductById(ctx,id)
}

func (s *svc) CreateProduct(ctx context.Context,iteam_name string, price_in_centers int32, quantity int32) (project1.Product,error){
	return s.repo.CreateProduct(ctx,project1.CreateProductParams{
		IteamName:iteam_name,
		PriceInCenters:price_in_centers,
		Quantity:quantity,
	})
}

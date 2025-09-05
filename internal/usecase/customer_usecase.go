package usecase

import (
    "context"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
    "github.com/samObot19/salary-advance-loan-service/internal/repository"
)

type CustomerUsecase struct {
    repo         *repository.CustomerRepository
    canonicalList map[string]domain.Customer
}

func NewCustomerUsecase(repo *repository.CustomerRepository, canonicalList map[string]domain.Customer) *CustomerUsecase {
    return &CustomerUsecase{repo: repo, canonicalList: canonicalList}
}

func (u *CustomerUsecase) ValidateCustomer(customer domain.Customer) domain.ValidationResult {
    return domain.ValidateCustomer(customer, u.canonicalList)
}

func (u *CustomerUsecase) CreateCustomer(ctx context.Context, customer *domain.Customer) error {
    result := u.ValidateCustomer(*customer)
    if !result.Verified {
        return &result
    }
    return u.repo.Create(ctx, customer)
}

func (u *CustomerUsecase) GetCustomerByID(ctx context.Context, id string) (*domain.Customer, error) {
    return u.repo.GetByID(ctx, id)
}

func (u *CustomerUsecase) GetAllCustomers(ctx context.Context) ([]domain.Customer, error) {
    return u.repo.GetAll(ctx)
}

func (u *CustomerUsecase) UpdateCustomer(ctx context.Context, customer *domain.Customer) error {
    result := u.ValidateCustomer(*customer)
    if !result.Verified {
        return &result
    }
    return u.repo.Update(ctx, customer)
}

func (u *CustomerUsecase) DeleteCustomer(ctx context.Context, id string) error {
    return u.repo.Delete(ctx, id)
}

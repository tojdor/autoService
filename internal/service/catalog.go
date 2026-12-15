package service

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"autoservice/internal/model"
)

type CatalogService struct{ *scope }

type CarInput struct {
	Brand string `json:"brand"`
	Model string `json:"model"`
	Year  int    `json:"production_year"`
	VIN   string `json:"vin"`
	Plate string `json:"plate"`
}

type ServiceInput struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Price       json.Number `json:"price"`
	Minutes     int         `json:"duration_minutes"`
	Active      *bool       `json:"is_active"`
}

type PartInput struct {
	Name    string      `json:"name"`
	Article string      `json:"article"`
	Price   json.Number `json:"price"`
	Active  *bool       `json:"is_active"`
}

var pricePattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,9})(\.[0-9]{1,2})?$`)

func (s *CatalogService) Cars(owner *string) ([]model.Car, error) {
	return s.repo.Catalog.Cars(s.user, owner)
}

func (s *CatalogService) SaveCar(id string, v CarInput) (model.Result, error) {
	if v.Year > time.Now().Year()+1 {
		return model.Result{}, invalid("Проверьте год машины")
	}
	return s.repo.Catalog.SaveCar(model.Car{ID: id, ClientID: s.user.ID, Brand: v.Brand, Model: v.Model, ProductionYear: v.Year, VIN: strings.ToUpper(strings.TrimSpace(v.VIN)), Plate: strings.ToUpper(strings.TrimSpace(v.Plate))})
}

func (s *CatalogService) RemoveCar(id string) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	return s.repo.Catalog.RemoveCar(id, s.user.ID)
}

func (s *CatalogService) Services() ([]model.ServiceItem, error) {
	return s.repo.Catalog.Services(s.user.Role == model.Admin)
}

func (s *CatalogService) SaveService(id string, v ServiceInput) (model.Result, error) {
	if !pricePattern.MatchString(v.Price.String()) || v.Minutes < 1 || v.Minutes > 1440 {
		return model.Result{}, invalid("Проверьте стоимость и длительность услуги")
	}
	r, e := s.repo.Catalog.SaveService(id, v.Name, v.Description, v.Price, v.Minutes, v.Active)
	return s.record(r, e, "SAVE_SERVICE", "services", id)
}

func (s *CatalogService) Parts() ([]model.SparePart, error) { return s.repo.Catalog.Parts() }
func (s *CatalogService) SavePart(id string, v PartInput) (model.Result, error) {
	if !pricePattern.MatchString(v.Price.String()) {
		return model.Result{}, invalid("Проверьте цену")
	}
	r, e := s.repo.Catalog.SavePart(id, v.Name, v.Article, v.Price, v.Active)
	return s.record(r, e, "SAVE_PART", "spare_parts", id)
}

package repository

import (
	"encoding/json"

	"autoservice/internal/model"
)

const appointmentScope = "($2 IN ('ADMIN','MANAGER') OR ($2='CLIENT' AND a.client_id=$1) OR ($2='SPECIALIST' AND a.specialist_id=$1))"

type CatalogRepository struct{ *connection }

func (t *CatalogRepository) Cars(u model.User, owner *string) ([]model.Car, error) {
	return many[model.Car](t.connection, `SELECT c.* FROM cars c WHERE ($3::uuid IS NULL OR c.client_id=$3) AND
 (($2='CLIENT' AND c.client_id=$1) OR $2='ADMIN' OR ($2='MANAGER' AND $3::uuid IS NOT NULL)
 OR EXISTS(SELECT FROM appointments a WHERE a.car_id=c.id AND `+appointmentScope+`)) ORDER BY c.brand,c.id`, u.ID, u.Role, owner)
}

func (t *CatalogRepository) Car(id string) (model.Car, error) {
	return one[model.Car](t.connection, "SELECT * FROM cars WHERE id=$1", id)
}

func (t *CatalogRepository) SaveCar(c model.Car) (model.Result, error) {
	if c.ID == "" {
		return t.id("INSERT INTO cars(client_id,brand,model,production_year,vin,plate) VALUES($1,$2,$3,$4,$5,$6) RETURNING id", c.ClientID, c.Brand, c.Model, c.ProductionYear, c.VIN, c.Plate)
	}
	return t.update("UPDATE cars SET brand=$3,model=$4,production_year=$5,vin=$6,plate=$7 WHERE id=$1 AND client_id=$2 AND NOT is_archived", c.ID, c.ClientID, c.Brand, c.Model, c.ProductionYear, c.VIN, c.Plate)
}

func (t *CatalogRepository) RemoveCar(id, owner string) (model.Result, error) {
	used, e := t.exists("SELECT EXISTS(SELECT FROM appointments WHERE car_id=$1)", id)
	if e != nil {
		return model.Result{}, e
	}
	if used {
		return t.update("UPDATE cars SET is_archived=true WHERE id=$1 AND client_id=$2", id, owner)
	}
	return t.update("DELETE FROM cars WHERE id=$1 AND client_id=$2", id, owner)
}

func (t *CatalogRepository) Services(admin bool) ([]model.ServiceItem, error) {
	return many[model.ServiceItem](t.connection, "SELECT * FROM services WHERE is_active OR $1 ORDER BY name", admin)
}

func (t *CatalogRepository) CatalogService(id string) (model.ServiceItem, error) {
	return one[model.ServiceItem](t.connection, "SELECT * FROM services WHERE id=$1", id)
}

func (t *CatalogRepository) SaveService(id, name, desc string, price json.Number, minutes int, active *bool) (model.Result, error) {
	if id == "" {
		return t.id("INSERT INTO services(name,description,price,duration_minutes,is_active) VALUES($1,$2,$3,$4,coalesce($5,true)) RETURNING id", name, desc, price.String(), minutes, active)
	}
	return t.update("UPDATE services SET name=$2,description=$3,price=$4,duration_minutes=$5,is_active=coalesce($6,is_active) WHERE id=$1", id, name, desc, price.String(), minutes, active)
}

func (t *CatalogRepository) Parts() ([]model.SparePart, error) {
	return many[model.SparePart](t.connection, "SELECT * FROM spare_parts ORDER BY name")
}

func (t *CatalogRepository) SavePart(id, name, article string, price json.Number, active *bool) (model.Result, error) {
	if id == "" {
		return t.id("INSERT INTO spare_parts(name,article,price,is_active) VALUES($1,$2,$3,coalesce($4,true)) RETURNING id", name, article, price.String(), active)
	}
	return t.update("UPDATE spare_parts SET name=$2,article=$3,price=$4,is_active=coalesce($5,is_active) WHERE id=$1", id, name, article, price.String(), active)
}

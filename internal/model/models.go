package model

import (
	"encoding/json"
	"time"
)

type Role string

const (
	Client     Role = "CLIENT"
	Specialist Role = "SPECIALIST"
	Manager    Role = "MANAGER"
	Admin      Role = "ADMIN"
)

type User struct {
	ID                 string    `json:"id"`
	Email              string    `json:"email"`
	FullName           string    `json:"full_name"`
	Phone              string    `json:"phone"`
	Role               Role      `json:"role"`
	IsActive           bool      `json:"is_active"`
	MustChangePassword bool      `json:"must_change_password"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Car struct {
	ID             string `json:"id"`
	ClientID       string `json:"client_id"`
	Brand          string `json:"brand"`
	Model          string `json:"model"`
	ProductionYear int    `json:"production_year"`
	VIN            string `json:"vin"`
	Plate          string `json:"plate"`
	IsArchived     bool   `json:"is_archived"`
}

type ServiceItem struct {
	ID              string      `json:"id"`
	Name            string      `json:"name"`
	Description     string      `json:"description"`
	Price           json.Number `json:"price"`
	DurationMinutes int         `json:"duration_minutes"`
	IsActive        bool        `json:"is_active"`
}

type Schedule struct {
	ID           string    `json:"id"`
	SpecialistID string    `json:"specialist_id"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
}

type Slot struct {
	SpecialistID string    `json:"specialist_id"`
	FullName     string    `json:"full_name"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
}

type Appointment struct {
	ID              string            `json:"id"`
	ClientID        string            `json:"client_id"`
	CarID           string            `json:"car_id"`
	ServiceID       string            `json:"service_id"`
	SpecialistID    string            `json:"specialist_id"`
	StartsAt        time.Time         `json:"starts_at"`
	EndsAt          time.Time         `json:"ends_at"`
	Comment         string            `json:"comment"`
	Status          AppointmentStatus `json:"status"`
	RejectionReason *string           `json:"rejection_reason"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

type WorkOrder struct {
	ID            string          `json:"id"`
	AppointmentID string          `json:"appointment_id"`
	Status        WorkOrderStatus `json:"status"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type Work struct {
	ID           string      `json:"id"`
	WorkOrderID  string      `json:"work_order_id"`
	SpecialistID string      `json:"specialist_id"`
	Description  string      `json:"description"`
	Note         string      `json:"note"`
	Price        json.Number `json:"price"`
	Status       WorkStatus  `json:"status"`
	StartedAt    *time.Time  `json:"started_at"`
	FinishedAt   *time.Time  `json:"finished_at"`
}

type SparePart struct {
	ID       string      `json:"id"`
	Article  string      `json:"article"`
	Name     string      `json:"name"`
	Price    json.Number `json:"price"`
	IsActive bool        `json:"is_active"`
}

type PartOrder struct {
	ID          string          `json:"id"`
	WorkOrderID string          `json:"work_order_id"`
	SparePartID string          `json:"spare_part_id"`
	Quantity    int             `json:"quantity"`
	UnitPrice   json.Number     `json:"unit_price"`
	Status      PartOrderStatus `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Consultation struct {
	ID           string             `json:"id"`
	ClientID     string             `json:"client_id"`
	SpecialistID string             `json:"specialist_id"`
	Status       ConsultationStatus `json:"status"`
	RequestedAt  time.Time          `json:"requested_at"`
	StartedAt    *time.Time         `json:"started_at"`
	FinishedAt   *time.Time         `json:"finished_at"`
}

type Message struct {
	ID             string     `json:"id"`
	SenderID       string     `json:"sender_id"`
	ReceiverID     string     `json:"receiver_id"`
	AppointmentID  *string    `json:"appointment_id"`
	WorkOrderID    *string    `json:"work_order_id"`
	ConsultationID *string    `json:"consultation_id"`
	Body           string     `json:"body"`
	SentAt         time.Time  `json:"sent_at"`
	ReadAt         *time.Time `json:"read_at"`
}

type History struct {
	ID        int64     `json:"id"`
	Entity    string    `json:"entity"`
	EntityID  string    `json:"entity_id"`
	OldStatus *string   `json:"old_status"`
	NewStatus string    `json:"new_status"`
	ActorID   string    `json:"actor_id"`
	ChangedAt time.Time `json:"changed_at"`
}

type Audit struct {
	ID         int64     `json:"id"`
	ActorID    *string   `json:"actor_id"`
	Action     string    `json:"action"`
	TargetType *string   `json:"target_type"`
	TargetID   *string   `json:"target_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type Contact struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Role     Role   `json:"role"`
}

type Settings struct {
	ShopName string `json:"shop_name"`
}

type RoleProfile struct {
	UserID string `json:"user_id"`
}

type Credentials struct {
	User         User
	PasswordHash string `json:"-"`
	Version      int64  `json:"-"`
}

type OrderDetail struct {
	WorkOrder
	CarID          string        `json:"car_id"`
	ClientID       string        `json:"client_id"`
	SpecialistName string        `json:"specialist_name"`
	Total          json.Number   `json:"total"`
	Works          []Work        `json:"works"`
	Parts          []OrderedPart `json:"parts"`
}

type OrderedPart struct {
	PartOrder
	Name    string `json:"name"`
	Article string `json:"article"`
}

type Result struct {
	ID string `json:"id,omitempty"`
	OK bool   `json:"ok,omitempty"`
}

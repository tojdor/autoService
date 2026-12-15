package model

type AppointmentStatus string

const (
	AppointmentNew        AppointmentStatus = "NEW"
	AppointmentConfirmed  AppointmentStatus = "CONFIRMED"
	AppointmentInProgress AppointmentStatus = "IN_PROGRESS"
	AppointmentDone       AppointmentStatus = "DONE"
	AppointmentCancelled  AppointmentStatus = "CANCELLED"
	AppointmentRejected   AppointmentStatus = "REJECTED"
)

type WorkOrderStatus string

const (
	WorkOrderCreated      WorkOrderStatus = "CREATED"
	WorkOrderInProgress   WorkOrderStatus = "IN_PROGRESS"
	WorkOrderWaitingParts WorkOrderStatus = "WAITING_PARTS"
	WorkOrderReady        WorkOrderStatus = "READY"
	WorkOrderClosed       WorkOrderStatus = "CLOSED"
	WorkOrderCancelled    WorkOrderStatus = "CANCELLED"
)

type WorkStatus string

const (
	WorkNotStarted WorkStatus = "NOT_STARTED"
	WorkInProgress WorkStatus = "IN_PROGRESS"
	WorkDone       WorkStatus = "DONE"
)

type PartOrderStatus string

const (
	PartOrderRequested PartOrderStatus = "REQUESTED"
	PartOrderOrdered   PartOrderStatus = "ORDERED"
	PartOrderReceived  PartOrderStatus = "RECEIVED"
	PartOrderCancelled PartOrderStatus = "CANCELLED"
)

type ConsultationStatus string

const (
	ConsultationRequested ConsultationStatus = "REQUESTED"
	ConsultationOpen      ConsultationStatus = "OPEN"
	ConsultationRejected  ConsultationStatus = "REJECTED"
	ConsultationFinished  ConsultationStatus = "FINISHED"
)

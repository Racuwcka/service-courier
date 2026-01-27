package entity

type OrderStatus string

const (
	OrderStatusCreated    OrderStatus = "created"
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusCooking    OrderStatus = "cooking"
	OrderStatusDelivering OrderStatus = "delivering"
	OrderStatusCompleted  OrderStatus = "completed"
)

// IsActive проверяет, является ли статус активным (курьер занят)
func (s OrderStatus) IsActive() bool {
	return s == OrderStatusCreated ||
		s == OrderStatusPending ||
		s == OrderStatusConfirmed ||
		s == OrderStatusCooking ||
		s == OrderStatusDelivering
}

func (s OrderStatus) String() string {
	return string(s)
}

func (s OrderStatus) Valid() bool {
	switch s {
	case OrderStatusCreated,
		OrderStatusPending,
		OrderStatusConfirmed,
		OrderStatusCooking,
		OrderStatusDelivering,
		OrderStatusCompleted:
		return true
	default:
		return false
	}
}

func GetActiveStatuses() []string {
	return []string{
		string(OrderStatusCreated),
		string(OrderStatusPending),
		string(OrderStatusConfirmed),
		string(OrderStatusCooking),
		string(OrderStatusDelivering),
	}
}

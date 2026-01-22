package entity

import "testing"

func TestOrderStatus_IsActive(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected bool
	}{
		{
			name:     "created is active",
			status:   OrderStatusCreated,
			expected: true,
		},
		{
			name:     "pending is active",
			status:   OrderStatusPending,
			expected: true,
		},
		{
			name:     "confirmed is active",
			status:   OrderStatusConfirmed,
			expected: true,
		},
		{
			name:     "cooking is active",
			status:   OrderStatusCooking,
			expected: true,
		},
		{
			name:     "delivering is active",
			status:   OrderStatusDelivering,
			expected: true,
		},
		{
			name:     "completed is not active",
			status:   OrderStatusCompleted,
			expected: false,
		},
		{
			name:     "unknown status is not active",
			status:   OrderStatus("unknown"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.IsActive()
			if result != tt.expected {
				t.Errorf("IsActive() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_Valid(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected bool
	}{
		{
			name:     "created is valid",
			status:   OrderStatusCreated,
			expected: true,
		},
		{
			name:     "pending is valid",
			status:   OrderStatusPending,
			expected: true,
		},
		{
			name:     "confirmed is valid",
			status:   OrderStatusConfirmed,
			expected: true,
		},
		{
			name:     "cooking is valid",
			status:   OrderStatusCooking,
			expected: true,
		},
		{
			name:     "delivering is valid",
			status:   OrderStatusDelivering,
			expected: true,
		},
		{
			name:     "completed is valid",
			status:   OrderStatusCompleted,
			expected: true,
		},
		{
			name:     "unknown status is not valid",
			status:   OrderStatus("invalid"),
			expected: false,
		},
		{
			name:     "empty status is not valid",
			status:   OrderStatus(""),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.Valid()
			if result != tt.expected {
				t.Errorf("Valid() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_String(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected string
	}{
		{
			name:     "created string",
			status:   OrderStatusCreated,
			expected: "created",
		},
		{
			name:     "completed string",
			status:   OrderStatusCompleted,
			expected: "completed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.status.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestGetActiveStatuses(t *testing.T) {
	result := GetActiveStatuses()

	expected := []string{
		string(OrderStatusCreated),
		string(OrderStatusPending),
		string(OrderStatusConfirmed),
		string(OrderStatusCooking),
		string(OrderStatusDelivering),
	}

	if len(result) != len(expected) {
		t.Fatalf("GetActiveStatuses() returned %d statuses, want %d", len(result), len(expected))
	}

	statusMap := make(map[string]bool)
	for _, status := range result {
		statusMap[status] = true
	}

	for _, expectedStatus := range expected {
		if !statusMap[expectedStatus] {
			t.Errorf("GetActiveStatuses() missing status: %s", expectedStatus)
		}
	}

	if statusMap[string(OrderStatusCompleted)] {
		t.Errorf("GetActiveStatuses() should not include 'completed'")
	}
}

package model

import (
    "fmt"
    "regexp"
    "time"

    "github.com/google/uuid"
)

type Subscription struct {
    ID          uuid.UUID  `json:"id" db:"id"`
    ServiceName string     `json:"service_name" db:"service_name"`
    Price       int        `json:"price" db:"price"`
    UserID      uuid.UUID  `json:"user_id" db:"user_id"`
    StartDate   time.Time  `json:"start_date" db:"start_date"`
    EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"`
    CreatedAt   time.Time  `json:"created_at,omitempty" db:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at,omitempty" db:"updated_at"`
}

// CreateRequest принимает start_date и end_date в формате "MM-YYYY"
type CreateRequest struct {
    ServiceName string     `json:"service_name" binding:"required"`
    Price       int        `json:"price" binding:"required,gt=0"`
    UserID      uuid.UUID  `json:"user_id" binding:"required"`
    StartDate   string     `json:"start_date" binding:"required"`
    EndDate     *string    `json:"end_date,omitempty"` // опционально
}

// UpdateRequest все поля опциональны, кроме id в URL
type UpdateRequest struct {
    ServiceName *string    `json:"service_name,omitempty"`
    Price       *int       `json:"price,omitempty" binding:"omitempty,gt=0"`
    StartDate   *string    `json:"start_date,omitempty"`
    EndDate     *string    `json:"end_date,omitempty"`
}

type CostResponse struct {
    TotalCost int `json:"total_cost"`
}

// Валидация формата "MM-YYYY"
var monthYearRegex = regexp.MustCompile(`^(0[1-9]|1[0-2])-(\d{4})$`)

func ParseMonthYear(s string) (time.Time, error) {
    if !monthYearRegex.MatchString(s) {
        return time.Time{}, fmt.Errorf("invalid format: %s, expected MM-YYYY", s)
    }
    t, err := time.Parse("01-2006", s)
    if err != nil {
        return time.Time{}, err
    }
    return t, nil
}

// ParseMonthYearEnd парсит "MM-YYYY" и возвращает последний день месяца
func ParseMonthYearEnd(s string) (time.Time, error) {
    start, err := ParseMonthYear(s)
    if err != nil {
        return time.Time{}, err
    }
    // последний день месяца
    end := time.Date(start.Year(), start.Month()+1, 0, 0, 0, 0, 0, time.UTC)
    return end, nil
}
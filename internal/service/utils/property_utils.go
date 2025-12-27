package utils

import (
	"database/sql"
	"real-estate-api/internal/model"
)

func ToPropertyDto(property *model.Property) model.PropertyDTO {
	if property != nil {
		return model.PropertyDTO{
			ID:           property.Model.ID,
			PropertyType: property.PropertyType,
			Area:         property.Area,
			YearBuilt:    property.YearBuilt,
			Construction: property.Construction,
		}
	}
	return model.PropertyDTO{}
}

func GetPropertyIdPointer(propertyId uint) *sql.NullInt64 {
	if propertyId == 0 {
		return &sql.NullInt64{Valid: false}
	}
	return &sql.NullInt64{Int64: int64(propertyId)}
}

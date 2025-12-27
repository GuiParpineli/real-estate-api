package types

type UtilizationType int

const (
	DailyCommute UtilizationType = iota
	CommercialUse
	DailyCommuteAndCommercial
	Others
)

func (u UtilizationType) String() string {
	switch u {
	case DailyCommute:
		return "Locomoção diária"
	case CommercialUse:
		return "Uso comercial"
	case DailyCommuteAndCommercial:
		return "Locomoção diária e uso comercial"
	default:
		return "Não informado"
	}
}

func GetUtilizationType(input string) UtilizationType {
	switch input {
	case "Locomoção diária":
		return DailyCommute
	case "Uso comercial":
		return CommercialUse
	case "Locomoção diária e uso comercial":
		return DailyCommuteAndCommercial
	default:
		return Others
	}
}

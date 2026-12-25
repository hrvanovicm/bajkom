package shared

type ForecastCondition string

const (
	ConditionClear        ForecastCondition = "clear"
	ConditionPartlyCloudy ForecastCondition = "partly_cloudy"
	ConditionCloudy       ForecastCondition = "cloudy"
	ConditionFog          ForecastCondition = "fog"
	ConditionRain         ForecastCondition = "rain"
	ConditionSnow         ForecastCondition = "snow"
	ConditionThunder      ForecastCondition = "thunder"
)

type Forecast struct {
	Date            string            `bson:"forecastDate" json:"date"`
	TemperatureMin  float64           `bson:"temperatureMin" json:"temperatureMin"`
	TemperatureMax  float64           `bson:"temperatureMax" json:"temperatureMax"`
	Condition       ForecastCondition `bson:"condition" json:"condition"`
	UVIndexMax      float64           `bson:"uvIndexMax" json:"uvIndexMax"`
	ShowersMax      float64           `bson:"showersMax" json:"showersMax"`
	RainMax         float64           `bson:"rainMax" json:"rainMax"`
	MaxWindSpeed10M float64           `bson:"maxWindSpeed10M" json:"maxWindSpeed10M"`
}

func (c ForecastCondition) Valid() bool {
	switch c {
	case ConditionClear, ConditionPartlyCloudy, ConditionCloudy, ConditionFog,
		ConditionRain, ConditionSnow, ConditionThunder:
		return true
	}
	return false
}

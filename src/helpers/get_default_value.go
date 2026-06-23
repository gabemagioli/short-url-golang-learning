package helpers

func GetDefaultValue(value any, defaultValue any) any {
	if value != nil {
		return value
	}
	return defaultValue
}

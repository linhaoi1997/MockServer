package handle_func

import "fmt"

func convertMap(oMap *map[string]interface{}) *map[string]string {
	newMap := make(map[string]string)
	if oMap == nil {
		return &newMap
	}
	for key, value := range *oMap {
		if strVal, ok := value.(string); ok {
			newMap[key] = strVal
		} else {
			fmt.Printf("Failed to convert value for key %s to string\n", key)
		}
	}

	return &newMap
}

func convertMapM(oMap *map[string]interface{}) *map[string]map[string]interface{} {
	newMap := make(map[string]map[string]interface{})

	if oMap == nil {
		return &newMap
	}

	for key, value := range *oMap {
		if strVal, ok := value.(map[string]interface{}); ok {
			newMap[key] = strVal
		} else {
			fmt.Printf("Failed to convert value for key %s to map[string]string\n", key)
		}
	}

	return &newMap
}

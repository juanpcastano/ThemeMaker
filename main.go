package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func processJSON(themeMap map[string]interface{}, template interface{}) interface{} {
	switch v := template.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, value := range v {
			result[key] = processJSON(themeMap, value)
		}
		return result
	case []interface{}:
		// Si es un array, procesar cada elemento recursivamente
		resultArray := make([]interface{}, len(v))
		for i, item := range v {
			resultArray[i] = processJSON(themeMap, item)
		}
		return resultArray
	case string:
		// Si es string, verificar si es una clave del theme
		if hexColor, exists := themeMap[v]; exists {
			return hexColor
		}
		return v
	default:
		// Para otros tipos (números, booleanos, null), mantener el valor original
		return v
	}
}

func main() {
	// Leer el archivo theme.json
	themeData, err := os.ReadFile("theme.json")
	if err != nil {
		log.Fatal("Error leyendo theme.json:", err)
	}

	// Leer el archivo template.json
	templateData, err := os.ReadFile("template.json")
	if err != nil {
		log.Fatal("Error leyendo template.json:", err)
	}

	// Parsear theme.json como interface{}
	var themeMap map[string]interface{}
	if err := json.Unmarshal(themeData, &themeMap); err != nil {
		log.Fatal("Error parseando theme.json:", err)
	}

	// Parsear template.json como interface{}
	var template interface{}
	if err := json.Unmarshal(templateData, &template); err != nil {
		log.Fatal("Error parseando template.json:", err)
	}

	// Procesar el template
	result := processJSON(themeMap, template)

	// Convertir el resultado a JSON
	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal("Error generando JSON resultante:", err)
	}

	// Mostrar el resultado
	fmt.Println(string(resultJSON))

	// Guardar el resultado
	err = os.WriteFile("output.json", resultJSON, 0644)
	if err != nil {
		log.Fatal("Error guardando output.json:", err)
	}

	fmt.Println("Proceso completado. Resultado guardado en output.json")
}

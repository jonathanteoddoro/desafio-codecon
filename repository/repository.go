package repository

import (
	"desafio-codecon/model"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
)

func WriteJSON(filename string, data model.Data) {
	json_data := ListAllUsers(filename)
	json_data = append(json_data, data)

	jsonData, _ := json.MarshalIndent(json_data, "", "    ")

	err := os.WriteFile(filename, jsonData, 0666)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("deu bom")

}

func FindSuperUsers(filename string) []model.Data {
	json_data := ListAllUsers(filename)

	superUsers := []model.Data{}

	for _, value := range json_data {
		if value.Score >= 900 && value.Active {
			superUsers = append(superUsers, value)
		}
	}
	return superUsers
}

func FindTopCountries(filename string) []model.Par {
	super_users := FindSuperUsers(filename)

	frequency := make(map[string]int)
	for _, value := range super_users {
		frequency[value.Country]++
	}

	pares := make([]model.Par, 0, len(frequency))
	for key, value := range frequency {
		pares = append(pares, model.Par{Chave: key, Valor: value})
	}

	sort.Slice(pares, func(i, j int) bool {
		return pares[i].Valor > pares[j].Valor
	})

	return pares[:5]
}

func ListAllUsers(filename string) []model.Data {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return []model.Data{}
	}
	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return []model.Data{}
	}

	var json_data []model.Data
	err = json.Unmarshal(byteValue, &json_data)
	if err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
		return []model.Data{}
	}
	return json_data
}

func TeamInsights(filename string) map[string]model.Insights {
	json_data := ListAllUsers(filename)

	teams := make(map[string]model.Insights)
	for _, value := range json_data {
		insight := teams[value.Team.Name]
		insight.TotalMembros++
		if value.Active {
			insight.ActiveMembers++
		}
		if value.Team.Leader {
			insight.Leaders++
		}
		for _, i := range value.Team.Project {
			if i.Completed {
				insight.FinishedProjects++
			}
		}
		insight.ActivePercentage = int64(float32(insight.ActiveMembers) / float32(insight.TotalMembros) * 100)
		teams[value.Team.Name] = insight
	}
	return teams
}

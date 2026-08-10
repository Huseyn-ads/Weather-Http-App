package geo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GeoData struct {
	City string `json:"city"`
}

type CityResBool struct {
	Error bool `json:"error"`
}

func GetMyLocation(city string) (*GeoData, error) {
	if city != "" {
		isCity := checkCity(city)
		if !isCity {
			panic("There is no city named like this...")
		}
		return &GeoData{
			City: city,
		}, nil
	}

	client := &http.Client{}

	req, err := http.NewRequest(
		"GET",
		"https://ipapi.co/json/",
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "ipapi.co/#go-v1.5")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API ERROR: %s", resp.Status)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var geo GeoData

	err = json.Unmarshal(body, &geo)
	if err != nil {
		return nil, err
	}

	return &geo, nil
}

func checkCity(city string) bool {
	postBody, _ := json.Marshal(map[string]string{"city": city})
	resp, err := http.Post("https://countriesnow.space/api/v0.1/countries/population/cities", "", bytes.NewBuffer(postBody))
	if err != nil {
		return false
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return false
	}

	var cityResB CityResBool

	err = json.Unmarshal(body, &cityResB)
	if err != nil {
		return false
	}

	return !cityResB.Error

}

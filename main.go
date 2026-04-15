package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type Device struct {
	Company              string         `json:"company"`
	City                 string         `json:"city"`
	ProductionSite       string         `json:"production_site"`
	Name                 string         `json:"name"`
	Manufacturer         string         `json:"manufacturer"`
	Model                string         `json:"model"`
	InventoryNumber      string         `json:"inventory_number"`
	ReleaseData          string         `json:"release_data"`
	SerialNumber         string         `json:"serial_number"`
	MeasurementRange     string         `json:"measurement_range"`
	Accuracy             string         `json:"accuracy"`
	Grsi                 string         `json:"grsi_number"`
	VerificationInterval int            `json:"verification_interval"`
	Archived             bool           `json:"archived"`
	Scope                string         `json:"scope"`
	Status               string         `json:"status"`
	Nomenclature         string         `json:"nomenclature"`
	Verifications        []Verification `json:"verifications"`
}

type Verification struct {
	Date           string  `json:"date"`
	ValidUntil     string  `json:"valid_until"`
	Result         string  `json:"result"`
	ProtocolNumber string  `json:"protocol_number"`
	Organization   string  `json:"organization"`
	Comment        string  `json:"comment"`
	DocumentUrl    string  `json:"document_url"`
	Price          float64 `json:"price"`
}

func getString(row []string, index int) string {
	if index < len(row) {
		strTrim := strings.TrimSpace(row[index])
		return strings.ReplaceAll(strTrim, "\n", " ")
	}
	return ""
}

func getVerifications(row []string, start int) []Verification {

	verifications := []Verification{}

	for i := start; i < len(row); i += 5 {

		v := Verification{}
		dataVerification := strings.Fields(row[i])

		if len(dataVerification) >= 3 {
			v.Date = dataVerification[1]
			v.ValidUntil = dataVerification[2]
			v.ProtocolNumber = dataVerification[0]
			v.Organization = getString(row, i+1)
			v.Price, _ = strconv.ParseFloat(getString(row, i+2), 64)
			verifications = append(verifications, v)
		}

	}

	return verifications

}

func main() {
	start := time.Now()
	f, err := excelize.OpenFile("Данные.xlsx")
	if err != nil {
		fmt.Println("Ошибка открытия файла:", err)
		return
	}
	defer f.Close()

	rows, err := f.Rows("Перечень СИ")
	if err != nil {
		fmt.Println("Ошибка чтения листа:", err)
		return
	}

	var devices []Device
	rowCounter := 0

	for rows.Next() {
		rowCounter++
		row, _ := rows.Columns()

		if rowCounter <= 1 || len(row) == 0 {
			continue
		}

		d := Device{
			Company:          getString(row, 1),
			City:             "Новосибирск",
			InventoryNumber:  "б/н",
			ProductionSite:   getString(row, 2),
			Name:             getString(row, 4),
			Manufacturer:     getString(row, 5),
			Model:            getString(row, 6),
			SerialNumber:     getString(row, 7),
			ReleaseData:      getString(row, 8),
			MeasurementRange: getString(row, 9),
			Accuracy:         getString(row, 10),
			Grsi:             getString(row, 11),
			Scope:            getString(row, 14),
			Status:           getString(row, 16),
		}
		d.VerificationInterval, _ = strconv.Atoi(getString(row, 12))

		verifications := getVerifications(row, 39)
		d.Verifications = verifications

		devices = append(devices, d)
	}

	jsonData, err := json.MarshalIndent(devices, "", "  ")
	if err != nil {
		fmt.Println("Ошибка маршалинга:", err)
		return
	}

	err = os.WriteFile("raw.json", jsonData, 0644)
	if err != nil {
		fmt.Println("Ошибка записи файла:", err)
	} else {
		fmt.Println("Готово! Данные сохранены в raw.json")
	}
	fmt.Println("Slow took:", time.Since(start))
}

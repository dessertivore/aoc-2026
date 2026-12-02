package utils

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func getCookie() string {
	data, err := os.ReadFile("./cookie.txt")
	if err != nil {
		fmt.Println(err)
	}
	return string(data)
}
func GetInput(year, day string) string {
	cookie := getCookie()
	req, err := http.NewRequest("GET", fmt.Sprintf("https://adventofcode.com/%s/day/%s/input", year, day), nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: cookie})
	if err != nil {
		fmt.Println(err)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
	}
	return string(body)

}

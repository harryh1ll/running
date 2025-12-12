package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

func Getter() {
	// Your Overpass query
	query := `
[bbox:30.618338,-96.323712,30.591028,-96.330826]
[out:json]
[timeout:90];
way(30.626917110746, -96.348809105664, 30.634468750236, -96.339893442898);
out geom;
`

	// https: //overpass-api.de/api/map?bbox=-2.0129,53.2157,-1.8447,53.3641
	const overpass_url string = "https://overpass-api.de/api/interpreter"
	params := url.Values{}
	params.Set("data", query)

	// Send POST request
	resp, err := http.Post(
		"https://overpass-api.de/api/interpreter",
		"application/x-www-form-urlencoded",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	// Pretty-print JSON
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		log.Fatal(err)
	}

	fmt.Println(pretty.String())
}

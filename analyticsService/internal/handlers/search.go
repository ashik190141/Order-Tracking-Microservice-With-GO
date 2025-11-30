package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
)

func SearchOrders(es *elasticsearch.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")

		body := `{
			"query": {
				"multi_match": {
					"query": "` + query + `",
					"fields": ["customer_id", "order_id", "status"]
				}
			}
		}`

		res, _ := es.Search(
			es.Search.WithIndex("orders"),
			es.Search.WithBody(strings.NewReader(body)),
		)

		var result map[string]interface{}
		json.NewDecoder(res.Body).Decode(&result)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

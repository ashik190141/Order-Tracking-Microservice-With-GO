package elasticsearch

import (
	"crypto/tls"
	"log"
	"net/http"
	"os"

	elastic "github.com/elastic/go-elasticsearch/v8"
)

func NewClient() *elastic.Client {
	cfg := elastic.Config{
		Addresses: []string{
			os.Getenv("ELASTIC_URL"),
		},
		Username: os.Getenv("ELASTIC_USER"),
		Password: os.Getenv("ELASTIC_PASSWORD"),
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	es, err := elastic.NewClient(cfg)
	if err != nil {
		log.Fatalf("❌ Elasticsearch connection failed: %v", err)
	}

	log.Println("🚀 Connected to Elasticsearch")
	return es
}

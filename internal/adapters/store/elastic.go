package elastic

import "github.com/elastic/go-elasticsearch/v8"

type Elastic struct {
	client *elasticsearch.Client
}

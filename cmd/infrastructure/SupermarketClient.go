package infrastructure

import (
	"net/http"
	"time"
)

type ISupermarketClient interface {
	QueueJob(fakeApiContext FakeApiContext)
}

type SupermarketClientSettings struct {
	DelayBetweenMs int
}

type FakeApiContext struct {
	Url     string
	Method  string
	Headers map[string]string
	Cookies []*http.Cookie
	Body    string
	Result  chan string
}

type SupermarketClient struct {
	settings SupermarketClientSettings
	jobQueue chan FakeApiContext
}

func (receiver *SupermarketClient) processJobs() {
	delay := time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond
	ticker := time.NewTicker(delay)

	go func() {
		for job := range receiver.jobQueue {
			<-ticker.C

			println("Processing job for URL:", job.Url)

			job.Result <- "Fake response for " + job.Url

		}
	}()
}

func (receiver *SupermarketClient) QueueJob(fakeApiContext FakeApiContext) {
	receiver.jobQueue <- fakeApiContext
}

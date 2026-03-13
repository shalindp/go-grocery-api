package infrastructure

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"
)

type ISupermarketClient interface {
	GetCategories() SupermarketRequest
}

type SupermarketClientSettings struct {
	DelayBetweenMs int
	BatchSize      int
	baseUrl        string
	headers        map[string]string
	cookies        []*http.Cookie
}

type SupermarketRequest struct {
	Request      *http.Request
	RawResult    chan []byte
	Result       chan interface{}
	ResponseType interface{}
}

type SupermarketClient struct {
	httpClient *http.Client
	settings   SupermarketClientSettings
	jobQueue   chan SupermarketRequest
}

func (receiver *SupermarketClient) processJobs() {
	if receiver.settings.BatchSize <= 0 {
		receiver.settings.BatchSize = 1
	}

	go func() {
		timeoutEnabled := receiver.settings.DelayBetweenMs > 0
		var batchTimer *time.Timer

		for {
			batch := make([]SupermarketRequest, 0, receiver.settings.BatchSize)

			collecting := true

			if timeoutEnabled {
				batchTimer = time.NewTimer(time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond)
				defer batchTimer.Stop()
			}

			for collecting {
				if timeoutEnabled {
					select {
					case job, ok := <-receiver.jobQueue:
						if !ok {
							return
						}
						batch = append(batch, job)

						if !batchTimer.Stop() {
							<-batchTimer.C
						}
						batchTimer.Reset(time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond)

						if len(batch) >= receiver.settings.BatchSize {
							collecting = false
						}
					case <-batchTimer.C:
						collecting = false
					}
				} else {
					job, ok := <-receiver.jobQueue
					if !ok {
						return
					}
					batch = append(batch, job)

					if len(batch) >= receiver.settings.BatchSize {
						collecting = false
					}
				}
			}

			if len(batch) == 0 {
				continue
			}

			var wg sync.WaitGroup
			for _, job := range batch {
				wg.Add(1)
				go func(j SupermarketRequest) {
					defer wg.Done()
					// process the job (e.g. make the API call)
					resp, op := receiver.httpClient.Do(j.Request)
					defer resp.Body.Close()
					body, err := io.ReadAll(resp.Body)
					if err != nil {
						println("failed to read response: %w", j.Request.URL.Path, err)
					}

					println("[processJobs] Sending result for:", resp, op)

					if j.ResponseType != nil {
						if err := json.Unmarshal(body, j.ResponseType); err != nil {
							println("failed to unmarshal response:", err)
						}
						j.Result <- j.ResponseType
					} else {
						j.RawResult <- body
					}
				}(job)
			}
			wg.Wait()
		}
	}()
}

func (receiver *SupermarketClient) QueueJob(fakeApiContext SupermarketRequest) {
	receiver.jobQueue <- fakeApiContext
}

func (receiver *SupermarketClient) AddHeaders(req *http.Request) {
	for key, value := range receiver.settings.headers {
		req.Header.Set(key, value)
	}
}

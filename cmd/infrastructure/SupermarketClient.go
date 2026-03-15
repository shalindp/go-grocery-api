package infrastructure

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type ISupermarketClient interface {
	GetCategories() *[]*common.SuperMarketCategory
	GetProductPrice(storeId string, storeSKu string) *common.Price
	GetProducts() SupermarketRequest
}

type SupermarketClientSettings struct {
	DelayBetweenMs int
	BatchSize      int
	baseUrl        string
	headers        map[string]string
	cookies        []*http.Cookie
}

type SupermarketRequest struct {
	Request   *http.Request
	ParseType interface{}
	Result    chan SupermarketResult
}

type SupermarketResult struct {
	HttpResponse *http.Response
	Value        interface{}
}

type SupermarketClient struct {
	httpClient *http.Client
	logger     *zerolog.Logger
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
					resp, _ := receiver.httpClient.Do(j.Request)
					defer resp.Body.Close()
					body, err := io.ReadAll(resp.Body)
					if err != nil {
						receiver.logger.Error().Err(err).Str("path", j.Request.URL.Path).Msg("failed to read response")
					}

					//receiver.logger.Debug().Str("query", j.Request.URL.RawQuery).Int("status", resp.StatusCode).Msg("sending result")
					if resp.StatusCode != http.StatusOK {
						receiver.logger.Error().Int("status", resp.StatusCode).Str("path", j.Request.URL.Path).Msg("received non-success status code")
					}

					if j.ParseType != nil {
						if err := json.Unmarshal(body, j.ParseType); err != nil {
							receiver.logger.Error().Err(err).Msg("failed to unmarshal response")
						}

						t := SupermarketResult{
							HttpResponse: resp,
							Value:        j.ParseType,
						}

						j.Result <- t
					}
				}(job)
			}
			wg.Wait()
		}
	}()
}

func (receiver *SupermarketClient) QueueJob(supermarketRequest SupermarketRequest) {
	receiver.jobQueue <- supermarketRequest
}

func (receiver *SupermarketClient) AddHeaders(req *http.Request) {
	for key, value := range receiver.settings.headers {
		req.Header.Set(key, value)
	}
}
